package main

import (
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/wit"
)

func TestSendAudioToWit() {
	audioChunk := audio.AudioChunk{
		CorrelationId: "3ce1f3a8-7590-4214-a417-546f6daccca9",
		VideoID:       39,
		ChunkID:       1,
		ChunkPath:     "tmp/audios/39-chunk-1.wav",
		TotalChunk:    1,
		Lang:          "AR",
	}
	witManager := wit.NewWit()
	witManager.SendDictationRequest(audioChunk)
}

func main() {
	TestSendAudioToWit()
}
