package audio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"transcribe_video_microservice/services/rabbitmq"

	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
)

const FRAME_SIZE = 0.02           // 20ms chunks for RMS calculation
const MAX_ENERGY_THRESHOLD = 0.1  // 10% of the max energy
const WHITE_NOISE_DURATION = 0.25 // 250ms
const SAMPLE_RATE = 44100

type AudioChunk struct {
	VideoID   int
	ChunkID   int
	ChunkPath string
}

func whiteNoise() []int {
	whiteNoiseArray := make([]int, WHITE_NOISE_DURATION*SAMPLE_RATE)
	for i := 0; i < len(whiteNoiseArray); i++ {
		whiteNoiseArray[i] = 0
	}
	return whiteNoiseArray
}

// Extract audio from video using FFmpeg
func ExtractAudioFromLocal(videoFile string, outputAudio string) (string, error) {
	var stderr bytes.Buffer

	cmd := exec.Command("ffmpeg", "-i", videoFile, "-ac", "1", "-vn", "-ar", fmt.Sprintf("%d", SAMPLE_RATE), "-sample_fmt", "s16", outputAudio)
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		log.Printf("Error extracting audio: %s", stderr.String())
		return "", err
	}
	return outputAudio, nil
}

// TODO: extract audio from minio object (video)

func LoadAudioDataFromLocal(audioFile string) (*audio.IntBuffer, error) {
	file, err := os.Open(audioFile)
	if err != nil {
		log.Fatalf("Error opening audio file: %v", err)
		return nil, err
	}
	defer file.Close()

	decoder := wav.NewDecoder(file)
	if !decoder.IsValidFile() {
		log.Fatalf("Invalid audio file: %s", audioFile)
		return nil, fmt.Errorf("Invalid WAV file")
	}

	pcmBuffer, err := decoder.FullPCMBuffer()
	if err != nil {
		log.Fatalf("Error reading audio file: %v", err)
		return nil, err
	}

	return pcmBuffer, nil
}

func ChunckAudio(buf *audio.IntBuffer, videoId int, chunckDuration float64) {
	silenceThreshold := calculateThresholdSilence(buf, SAMPLE_RATE)
	silenceDuration := 0.25
	white := whiteNoise()

	samplesPerChunck := int(chunckDuration * float64(SAMPLE_RATE))
	samplesPerSilence := int(silenceDuration * float64(SAMPLE_RATE))

	currentChunck := &audio.IntBuffer{}
	silenceChunck := &audio.IntBuffer{}
	chunkId := 0
	for i := 0; i < len(buf.Data); i++ {
		if len(currentChunck.Data) < samplesPerChunck {
			currentChunck.Data = append(currentChunck.Data, buf.Data[i])
			continue
		}

		if isSilent(buf.Data[i], silenceThreshold) {
			silenceChunck.Data = append(silenceChunck.Data, buf.Data[i])
			if len(silenceChunck.Data) >= samplesPerSilence {
				currentChunck.Data = append(white, currentChunck.Data...)
				currentChunck.Data = append(currentChunck.Data, white...)
				chunkId++
				saveChunck(currentChunck, videoId, chunkId)
				currentChunck = &audio.IntBuffer{}
				silenceChunck = &audio.IntBuffer{}
			}
		} else {
			if len(silenceChunck.Data) > 0 {
				currentChunck.Data = append(currentChunck.Data, silenceChunck.Data...)
				silenceChunck = &audio.IntBuffer{}
			}
			currentChunck.Data = append(currentChunck.Data, buf.Data[i])
		}
	}

	// Add the final chunck if it exists
	if len(currentChunck.Data) > SAMPLE_RATE {
		chunkId++
		currentChunck.Data = append(white, currentChunck.Data...)
		currentChunck.Data = append(currentChunck.Data, white...)
		saveChunck(currentChunck, videoId, chunkId)
	}
}

func isSilent(sample int, silenceThreshold int) bool {
	return math.Abs(float64(sample)) < float64(silenceThreshold)
}

// Save chunck to disk
// AND publish chunck to RabbitMQ
func saveChunck(chunck *audio.IntBuffer, videoId int, chunkId int) {
	// TODO: update chunck filename
	filename := fmt.Sprintf("./tmp/labo/a/shancks/chunck-%d.wav", chunkId)

	chunck.Format = &audio.Format{
		NumChannels: 1,
		SampleRate:  SAMPLE_RATE,
	}
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Error creating chunck file: %v", err)
	}
	defer file.Close()

	encoder := wav.NewEncoder(file, SAMPLE_RATE, 16, 1, 1)
	if err := encoder.Write(chunck); err != nil {
		log.Printf("Error writing chunck file: %v", err)
	}
	if err := encoder.Close(); err != nil {
		log.Printf("Error closing chunck file: %v", err)
	}

	publishChunckToRabbitMQ(&AudioChunk{VideoID: videoId, ChunkPath: filename, ChunkID: chunkId})
}

func calculateRMS(audioBuffer *audio.IntBuffer, start int, end int) float64 {
	sum := 0
	for i := start; i < end; i++ {
		sum += audioBuffer.Data[i] * audioBuffer.Data[i]
	}
	return math.Sqrt(float64(sum) / float64(end-start))
}

func calculateThresholdSilence(audioBuffer *audio.IntBuffer, sampleRate int) int {
	frameSize := int(float64(sampleRate) * FRAME_SIZE) // 20ms
	maxEnergy := 0.0
	// Calculate RMS of the audio buffer
	for i := 0; i < len(audioBuffer.Data)/frameSize; i++ {
		start := i * frameSize
		end := start + frameSize
		if end > len(audioBuffer.Data) {
			end = len(audioBuffer.Data)
		}
		rms := calculateRMS(audioBuffer, start, end)
		if maxEnergy < rms {
			maxEnergy = rms
		}
	}
	return int(maxEnergy * 0.1)
}

func publishChunckToRabbitMQ(chunk *AudioChunk) {

	msg, err := json.Marshal(chunk)
	if err != nil {
		log.Printf("Error marshalling chunck: %v", err)
	}
	rabbitmq.Publisher(string(msg), os.Getenv("audio_chunk_queue"))
}
