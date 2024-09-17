package main

import (
	"log"
	"transcribe_video_microservice/services/audio"
)

func main() {
	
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
	audio.ChunckAudio(audioData, audioData.Format.SampleRate, 20, 2000, 0.5)
}