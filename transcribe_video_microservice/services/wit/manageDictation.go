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
	MAX_RETRIES = 5
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

type WitManager interface {
	TranscribeAudios() error
}

type witManager struct {
	repo             repository.TranscriptionRepo
	chunkCount       map[int]int
	mutex            sync.Mutex
	completedVideoID chan string
}

func NewWit(repo repository.TranscriptionRepo) WitManager {
	return &witManager{
		repo:             repo,
		chunkCount:       make(map[int]int),
		completedVideoID: make(chan string),
	}
}

func (w *witManager) sendDictationRequest(msg []byte) ([]byte, error) {
	var audioChunk audio.AudioChunk
	err := json.Unmarshal([]byte(msg), &audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}

	file, err := os.Open(audioChunk.ChunkPath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	fileContent, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	for attempt := 0; attempt < MAX_RETRIES; attempt++ {
		res, err := w.sendRequest(fileContent, audioChunk)
		if err == nil {
			log.Println("File uploaded successfully")
			return res, nil
		}

		log.Printf("Attempt %d failed: %v", attempt+1, err)
		delay := BASE_DELAY * time.Duration(attempt+1)
		log.Printf("Retrying in %v...", delay)
		time.Sleep(delay)

	}
	return nil
}

func (w *witManager) sendRequest(fileContent []byte, audioChunk audio.AudioChunk) ([]byte, error) {
	req, err := http.NewRequest("POST", API_URL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header = http.Header{
		"Authorization":     {fmt.Sprintf("Bearer %s", BearerFromLang(audioChunk.lang))},
		"Content-Type":      {"audio/wav"},
		"Transfer-Encoding": {"chunked"},
	}

	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	defer res.Body.Close()
	responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("Error reading response body:", err)
		return nil, err
	}
	return responseBody, nil
}

func DecodeReponse(msg []byte) ([]byte, error) {
	// Parse multiple JSON objects
	var jsonObjects []json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(msg))
	for decoder.More() {
		var obj json.RawMessage
		if err := decoder.Decode(&obj); err != nil {
			return nil, fmt.Errorf("error parsing JSON object: %w", err)
		}
		jsonObjects = append(jsonObjects, obj)
	}

	// Convert the array of objects to JSON
	jsonArray, err := json.Marshal(jsonObjects)
	if err != nil {
		return nil, fmt.Errorf("error converting objects to JSON array: %w", err)
	}

	return jsonArray, nil
}

func insertChunckData(audioChunk audio.AudioChunk, data []byte)
	err := w.repo.Create(&model.Transcription{
		VideoID:    audioChunk.VideoID,
		ChunkID:    audioChunk.ChunkID,
		Transcript: data,
		Lang:       audioChunk.Lang,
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
