package main

import (
	"edit_video_microservice/config"
	"edit_video_microservice/controllers"
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"edit_video_microservice/services/minio"
	"edit_video_microservice/services/rabbitmq"
	"log"
	"os"
	"time"
)

func main() {
	// import env variables
	config.ImportEnv()

	// db connection
	db, err := db.NewPostgresDB(os.Getenv("psqlInfo"))
	if err != nil {
		log.Fatal(err)
	}
	videoRepo := repository.NewVideoRepo(db)
	transcriptionRepo := repository.NewTranscriptionRepo(db)

	// rabbitmq connection
	rabbitmq := rabbitmq.NewRabbitMQ()
	if rabbitmq == nil {
		log.Fatalf("Error connecting to RabbitMQ: %v", err)
		return
	}
	err = rabbitmq.ConnectToQueue()
	if err != nil {
		log.Fatalf("Error connecting to RabbitMQ: %v", err)
		return
	}

	// minio connection
	minioService, err := minio.NewMinioService(minio.MinioConfig{
		Endpoint:        os.Getenv("MINIO_ENDPOINT"),
		AccessKeyID:     os.Getenv("MINIO_ACCESS_KEY"),
		SecretAccessKey: os.Getenv("MINIO_SECRET_KEY"),
		UseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
		ExpiryTime:      time.Hour * 1,
	})
	if err != nil {
		log.Fatalf("Error connecting to Minio: %v", err)
		return
	}

	// start listening and processing video to audio chunks
	go controllers.NewEditVideoController(
		rabbitmq,
		minioService,
		videoRepo,
		transcriptionRepo,
	).ProcessEditVideo([]byte(`{
		"CorrelationId": "123",
		"VideoId": 36
	}`))

	// keep the service running
	select {}
}
