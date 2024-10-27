package controllers

import (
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
		wit:             wit.NewWit(),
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
	log.Println("Processing chunk")
	var audioChunk audio.AudioChunk
	err := json.Unmarshal([]byte(msg), &audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	msgEditingQueue := audio.VideoTranscriptionReq{
		CorrelationId: audioChunk.CorrelationId,
		VideoId:       audioChunk.VideoID,
	}

	transcription, err := t.wit.SendDictationRequest(audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	err = t.repoTranscriber.Create(&model.Transcription{
		VideoID:    audioChunk.VideoID,
		ChunkID:    audioChunk.ChunkID,
		Transcript: transcription,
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
		err = t.redisClient.Expire(t.ctx, "video-"+string(audioChunk.VideoID), 5*time.Minute).Err()
		if err != nil {
			log.Println("Error setting expiration for processed chunks:", err)
			return err
		}
	}

	if int(prcessedChunks) == audioChunk.TotalChunk {
		jsonData, err := json.Marshal(msgEditingQueue)
		if err != nil {
			log.Println("Error marshalling audio chunk:", err)
			return err
		}
		log.Println("All chunks processed. Sending to video editing queue")
		t.rabbitmq.Publisher(string(jsonData), os.Getenv("transcriber_req_video_editing_queue"))
	}

	err = os.Remove(audioChunk.ChunkPath)
	if err != nil {
		log.Println("Error deleting audio chunk:", err)
	}

	return nil
}
