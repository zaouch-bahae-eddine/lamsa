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
	MAX_RETRIES = 5
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

type WitManagerInterface interface {
	SendDictationRequest(audioChunk audio.AudioChunk) ([]byte, error)
}

type WitManager struct{}

func NewWit() WitManagerInterface {
	return &WitManager{}
}

/**
*	the function send http request to wit api and return the response
*	@audioChunk audio.AudioChunk it must be queued message of audioChunk
**/
func (w *WitManager) SendDictationRequest(audioChunk audio.AudioChunk) ([]byte, error) {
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
		if err != nil {
			log.Printf("Attempt %d failed: %v", attempt+1, err)
		}

		formatData, err := w.DecodeWitReponse(res)
		if err == nil {
			log.Println("File uploaded successfully")
			return formatData, nil
		}

		log.Printf("Attempt %d failed: %v", attempt+1, err)
		delay := BASE_DELAY * time.Duration(attempt+1)
		log.Printf("Retrying in %v...", delay)
		time.Sleep(delay)
	}
	return nil, fmt.Errorf("request Blocked after %d tries for the audio chunk %v", MAX_RETRIES, audioChunk)
}

func (w *WitManager) sendRequest(fileContent []byte, audioChunk audio.AudioChunk) ([]byte, error) {
	req, err := http.NewRequest("POST", API_URL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header = http.Header{
		"Authorization":     {fmt.Sprintf("Bearer %s", BearerFromLang(audioChunk.Lang))},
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

func (w *WitManager) DecodeWitReponse(bodyRes []byte) ([]byte, error) {
	// Parse multiple JSON objects
	var jsonObjects []json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(bodyRes))
	for decoder.More() {
		var obj map[string]interface{}
		if err := decoder.Decode(&obj); err != nil {
			return nil, fmt.Errorf("error parsing JSON object: %w", err)
		}

		isFinal, notExists := obj["is_final"]
		if !notExists || isFinal == true {
			jsonObj, err := json.Marshal(obj)
			if err != nil {
				return nil, fmt.Errorf("error converting object to JSON: %w", err)
			}
			jsonObjects = append(jsonObjects, jsonObj)
		}
	}

	// Convert the array of objects to JSON
	jsonArray, err := json.Marshal(jsonObjects)
	if err != nil {
		return nil, fmt.Errorf("error converting objects to JSON array: %w", err)
	}
	return jsonArray, nil
}
