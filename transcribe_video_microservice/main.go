package main

import (
	"log"
	"os"
	"transcribe_video_microservice/config"
	"transcribe_video_microservice/controllers"
	"transcribe_video_microservice/db"
	"transcribe_video_microservice/db/repository"
	"transcribe_video_microservice/services/minio"
	"transcribe_video_microservice/services/rabbitmq"

	"github.com/redis/go-redis/v9"
)

func main() {
	//import env variables
	config.ImportEnv()

	//db connection
	db, err := db.NewPostgresDB(os.Getenv("psqlInfo"))
	if err != nil {
		log.Fatalf("Error connecting to DB: %v", err)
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
	// declare queues
	rabbitmq.DeclareQueue(os.Getenv("orchester_req_video_transcribe_queue"))
	rabbitmq.DeclareQueue(os.Getenv("audio_chunk_queue"))
	rabbitmq.DeclareQueue(os.Getenv("transcriber_req_video_editing_queue"))
	rabbitmq.DeclareQueue(os.Getenv("transcription_results_queue"))

	// minio connection
	minioService, err := minio.NewMinioService(minio.MinioConfig{
		Endpoint:        os.Getenv("MINIO_ENDPOINT"),
		AccessKeyID:     os.Getenv("MINIO_ACCESS_KEY"),
		SecretAccessKey: os.Getenv("MINIO_SECRET_KEY"),
		UseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
	})
	if err != nil {
		log.Fatalf("Error connecting to Minio: %v", err)
		return
	}

	// redis connection
	redisClient := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_URL"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	// start listening and processing video to audio chunks
	go controllers.NewAudioController(
		rabbitmq,
		videoRepo,
		minioService,
	).VideoToChunkedAudios()
	// start listening and processing audio chunks to transcribe
	go controllers.NewTranscriberController(
		transcriptionRepo,
		rabbitmq,
		redisClient,
	).TranscribeChunks()

	// keep the service running
	select {}
}
