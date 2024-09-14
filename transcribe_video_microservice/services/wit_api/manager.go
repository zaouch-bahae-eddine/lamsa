package witApiService

import (
    "bytes"
    "fmt"
    "io/ioutil"
    "log"
    "mime/multipart"
    "net/http"
    "os"
)

const WitAiToken = "YOUR_WIT_AI_TOKEN"

// Transcribe audio chunk with Wit.ai
func TranscribeWithWitAi(audioFile string) (string, error) {
    file, err := os.Open(audioFile)
    if err != nil {
        log.Fatalf("Failed to open audio file: %v", err)
        return "", err
    }
    defer file.Close()

    // Create a multipart form for sending the file
    var requestBody bytes.Buffer
    writer := multipart.NewWriter(&requestBody)
    formFile, err := writer.CreateFormFile("audio", audioFile)
    if err != nil {
        return "", err
    }
    _, err = io.Copy(formFile, file)
    if err != nil {
        return "", err
    }
    writer.Close()

    // Create the HTTP request
    req, err := http.NewRequest("POST", "https://api.wit.ai/speech", &requestBody)
    if err != nil {
        return "", err
    }

    // Set headers for Wit.ai API
    req.Header.Set("Authorization", "Bearer "+WitAiToken)
    req.Header.Set("Content-Type", writer.FormDataContentType())

    // Perform the request
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    // Read the response body
    body, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

    return string(body), nil
}
