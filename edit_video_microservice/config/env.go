package config

import (
	"fmt"
	"os"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "password"
	dbname   = "app_db"
	sslmode  = "disable"
)

func ImportEnv() {
	os.Setenv("RABBITMQ_URL", "amqp://admin:password@localhost:5672/")
	os.Setenv("video_queue", "video_queue")
	os.Setenv("audio_chunk_queue", "audio_chunk_queue")
	os.Setenv("transcriber_req_video_editing_queue", "transcriber_req_video_editing_queue")
	os.Setenv("orchester_req_video_transcribe_queue", "orchester_req_video_transcribe_queue")
	os.Setenv("transcription_results_queue", "transcription_results_queue")

	os.Setenv("MINIO_ENDPOINT", "localhost:9000")
	os.Setenv("MEDIA_BUCKET", "user-media")
	os.Setenv("MINIO_ACCESS_KEY", "admin")
	os.Setenv("MINIO_SECRET_KEY", "password")
	os.Setenv("MINIO_USE_SSL", "false")

	os.Setenv("REDIS_URL", "localhost:6379")
	os.Setenv("REDIS_PASSWORD", "mypassword")

	os.Setenv("psqlInfo",
		fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbname, sslmode,
		),
	)
}
