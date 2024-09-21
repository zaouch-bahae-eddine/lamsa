package wit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
	"transcribe_video_microservice/services/audio"
)

const (
	MAX_RETRIES = 3
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

func transcribeAudios() error {

}

func sendDictationRequest(msg string) error {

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
		err := sendRequest(API_URL, fileContent)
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

	req, err := http.NewRequest("POST", API_URL, bytes.NewBuffer([]byte(audioChunk.ChunkPath)))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return err
	}
	req.Header = http.Header{
		"Authorization": {"Bearer 2FCBH5UFRJJG3BGWPQK5PKLGSAOC6QKW"},
		"Content-Type":  {fmt.Sprintf("audio/raw;encoding=signed-integer;bits=16;rate=%d;endian=little", sampleRate)},
	}
}

func sendRequest(apiURL string, fileContent []byte) error {
	req, err := http.NewRequest("POST", apiURL, bytes.NewReader(fileContent))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "audio/wav")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
