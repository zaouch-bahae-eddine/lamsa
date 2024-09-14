package main

import (
	"log"
	"transcribe_video_microservice/services/rabbitmq"
)

func main() {
	// Listen to the RabbitMQ queue
	log.Println("Listening to the RabbitMQ queue...")
	rabbitmq.ListenToQueue(func(msg []byte) {
		// Process the video file
		log.Printf(string(msg))
	})
}