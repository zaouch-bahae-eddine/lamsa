package config

import (
	"os"
)

func ImportEnv() {
	os.Setenv("RABBITMQ_URL", "amqp://admin:password@localhost:5672/")
	os.Setenv("audio_chunk_queue", "audio_chunk_queue")
	os.Setenv("video_queue", "video_queue")
	os.Setenv("editing_video_queue", "editing_video_queue")
	os.Setenv("MEDIA_BUCKET", "user-media")
}
