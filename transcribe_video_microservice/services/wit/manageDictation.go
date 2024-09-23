package wit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
	"transcribe_video_microservice/db/model"
	"transcribe_video_microservice/db/repository"
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/rabbitmq"
)

const (
	MAX_RETRIES = 3
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

type WitManager struct {
	repo             repository.TranscriptionRepo
	chunkCount       map[int]int
	mutex            sync.Mutex
	completedVideoID chan string
}

func NewWit(repo repository.TranscriptionRepo) *WitManager {
	return &WitManager{
		repo:             repo,
		chunkCount:       make(map[int]int),
		completedVideoID: make(chan string),
	}
}

func TranscribeAudios() error {
	err := rabbitmq.ListenToQueue(sendDictationRequest, os.Getenv("audio_chunk_queue"), 3, 10)
	if err != nil {
		log.Println("ERROR FROM LISTEN TO QUEUE", err)
		return err
	}
	log.Println("QUEUE IS READING")
	return nil
}

// process queue msg
func sendDictationRequest(msg []byte) error {
	var audioChunk audio.AudioChunk
	err := json.Unmarshal([]byte(msg), &audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	file, err := os.Open(audioChunk.ChunkPath)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	fileContent, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	for attempt := 0; attempt < MAX_RETRIES; attempt++ {
		err := sendRequest(API_URL, fileContent, audioChunk)
		if err == nil {
			log.Println("File uploaded successfully")
			return nil
		}

		log.Printf("Attempt %d failed: %v", attempt+1, err)

		if attempt < MAX_RETRIES-1 {
			delay := BASE_DELAY * time.Duration(attempt+1)
			log.Printf("Retrying in %v...", delay)
			time.Sleep(delay)
		}
	}
	return nil
}

func (w *WitManager) sendRequest(apiURL string, fileContent []byte, audioChunk audio.AudioChunk) error {
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(fileContent))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header = http.Header{
		"Authorization": {"Bearer 2FCBH5UFRJJG3BGWPQK5PKLGSAOC6QKW"},
		"Content-Type":  {"audio/wav"},
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)

	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Error reading response body:", err)
		return err
	}

	err = w.repo.Create(&model.Transcription{
		VideoID:    audioChunk.VideoID,
		ChunkID:    audioChunk.ChunkID,
		Transcript: string(responseBody),
		Lang:       "en",
	})
	if err != nil {
		log.Println("Error saving transcription:", err)
		return err
	}

	w.mutex.Lock()
	w.chunkCount[audioChunk.VideoID]++
	count := w.chunkCount[audioChunk.VideoID]
	w.mutex.Unlock()

	if count == audioChunk.TotalChunk {
		rabbitmq.Publisher(fmt.Sprintf("%d", audioChunk.VideoID), os.Getenv("editing_video_queue"))
	}

	return nil
}
