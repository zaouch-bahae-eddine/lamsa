package main

import (
	"log"
	"transcribe_video_microservice/config"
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

	// Load audio data
	audioData, err := audio.LoadAudioDataFromLocal(outputAudio)
	if err != nil {
		log.Fatalf("Error loading audio data: %v", err)
	}
	audio.ChunckAudio(audioData, 20)
	wit.TranscribeAudios()
}
