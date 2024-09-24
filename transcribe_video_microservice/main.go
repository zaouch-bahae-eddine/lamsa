package main

import (
	"log"
	"os"
	"transcribe_video_microservice/config"
	"transcribe_video_microservice/db"
	"transcribe_video_microservice/db/repository"
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/wit"
)

func main() {
	config.ImportEnv()
	config.ImportDbEnv()
	// Extract audio from video
	// videoFile := "./tmp/labo/v/video.mp4"
	outputAudio := "./tmp/labo/a/audio.wav"
	// filename, err := audio.ExtractAudioFromLocal(videoFile, outputAudio)
	// log.Printf("Audio extracted successfully: %s", filename)
	// if err != nil {
	// 	log.Fatalf("Error extracting audio: %v", err)
	// }

	// Load audio data and chunk it
	audioData, err := audio.LoadAudioDataFromLocal(outputAudio)
	if err != nil {
		log.Fatalf("Error loading audio data: %v", err)
	}
	videoID := 1
	audio.ChunkAudio(audioData, videoID, 20)

	//db connection
	db, err := db.NewPostgresDB(os.Getenv("psqlInfo"))
	if err != nil {
		log.Fatalf("Error connecting to DB: %v", err)
	}

	repo := repository.NewTranscriptionRepo(db)
	witManager := wit.NewWit(repo)
	witManager.TranscribeAudios()
}
