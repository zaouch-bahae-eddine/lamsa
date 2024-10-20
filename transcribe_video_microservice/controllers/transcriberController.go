package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
	"transcribe_video_microservice/db/model"
	"transcribe_video_microservice/db/repository"
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/rabbitmq"
	"transcribe_video_microservice/services/wit"

	"github.com/redis/go-redis/v9"
)

const (
	MAX_RETRIES = 5
	BASE_DELAY  = 1 * time.Second
	API_URL     = "https://api.wit.ai/dictation?v=20240304"
)

type TranscriberControllerInterface interface {
	TranscribeChunks()
}

type TranscriberController struct {
	rabbitmq        rabbitmq.RabbitMQInterface
	repoTranscriber repository.TranscriptionRepoInterface
	wit             wit.WitManagerInterface
	redisClient     *redis.Client
	ctx             context.Context
}

func NewTranscriberController(repo repository.TranscriptionRepoInterface, rabbitmq rabbitmq.RabbitMQInterface, redisClient *redis.Client) TranscriberControllerInterface {
	return &TranscriberController{
		rabbitmq:        rabbitmq,
		repoTranscriber: repo,
		wit:             wit.NewWit(repo),
		redisClient:     redisClient,
		ctx:             context.Background(),
	}
}

func (t *TranscriberController) TranscribeChunks() {
	err := t.rabbitmq.ConnectToQueue()
	if err != nil {
		//log error
		log.Printf("error: %v", err)
	}
	defer t.rabbitmq.Close()

	err = t.rabbitmq.Consume(t.processChunk, os.Getenv("audio_chunk_queue"), 10, 150)
	if err != nil {
		log.Println("ERROR FROM LISTEN TO QUEUE", err)
	}
}

func (t *TranscriberController) processChunk(msg []byte) error {
	var audioChunk audio.AudioChunk
	err := json.Unmarshal([]byte(msg), &audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	res, err := t.wit.SendDictationRequest(audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	// Parse multiple JSON objects
	var jsonObjects []json.RawMessage
	decoder := json.NewDecoder(bytes.NewReader(res))
	for decoder.More() {
		var obj map[string]interface{}
		if err := decoder.Decode(&obj); err != nil {
			return fmt.Errorf("error parsing JSON object: %w", err)
		}

		isFinal, notExists := obj["is_final"]
		if !notExists || isFinal == true {
			jsonObj, err := json.Marshal(obj)
			if err != nil {
				return fmt.Errorf("error converting object to JSON: %w", err)
			}
			jsonObjects = append(jsonObjects, jsonObj)
		}
	}

	// Convert the array of objects to JSON
	jsonArray, err := json.Marshal(jsonObjects)
	if err != nil {
		return fmt.Errorf("error converting objects to JSON array: %w", err)
	}

	err = t.repoTranscriber.Create(&model.Transcription{
		VideoID:    audioChunk.VideoID,
		ChunkID:    audioChunk.ChunkID,
		Transcript: jsonArray,
		Lang:       audioChunk.Lang,
	})
	if err != nil {
		log.Println("Error saving transcription:", err)
		return err
	}
	prcessedChunks, err := t.redisClient.Incr(t.ctx, "video-"+string(audioChunk.VideoID)).Result()
	if err != nil {
		log.Println("Error incrementing processed chunks:", err)
		return err
	}

	if prcessedChunks == 1 {
		err = t.redisClient.Expire(t.ctx, "video-"+string(audioChunk.VideoID), 1*time.Hour).Err()
		if err != nil {
			log.Println("Error setting expiration for processed chunks:", err)
			return err
		}
	}

	if int(prcessedChunks) == audioChunk.TotalChunk {
		t.rabbitmq.Publisher(fmt.Sprintf("%d", audioChunk.VideoID), os.Getenv("editing_video_queue"))
	}

	return nil
}
