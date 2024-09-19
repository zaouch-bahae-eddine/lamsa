package wit

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const (
	MAX_RETRIES = 3
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

client := http.Client{}

type Chunk struct {
	ID   int
	Data []byte
}

func transcribeAudio(chunck Chunk, wg *sync.WaitGroup) (string, error) {

}

func sendDictationRequest(chunck Chunk, sampleRate int) (string, error) {
	req, err := http.NewRequest("POST", API_URL, bytes.NewBuffer(chunck.Data))
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return "", err
	}
	req.Header = http.Header{
		"Authorization": {"Bearer " + witToken},
		"Content-Type":  {fmt.Sprintf("audio/raw;encoding=signed-integer;bits=16;rate=%d;endian=little", sampleRate)},
}