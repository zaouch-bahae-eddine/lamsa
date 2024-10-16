package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/rabbitmq"
)

type AudioControllerInterface interface{}

type AudioController struct {
	rabbitmq *rabbitmq.RabbitMQ
	videoRep * repository.
}

type VideoTranscriptionReq struct {
	corelationId int
	videoId int
}

func NewAudioController(rmq *rabbitmq.RabbitMQ) AudioControllerInterface {
	return &AudioController{
		rabbitmq: rmq,
	}
}

func (a *AudioController) ChunkAudios() {

	//Listen to the queue orchester_req_video_transcribe_queue
	err := a.rabbitmq.ConnectToQueue()
	if err != nil {
		//log error
		log.Printf("error: %v", err)
	}
	defer a.rabbitmq.Close()

	a.rabbitmq.Consume()

}

func (a *AudioController) processChunk(msg []byte) {
	var audioChunk audio.AudioChunk
	err := json.Unmarshal([]byte(msg), &audioChunk)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
}
