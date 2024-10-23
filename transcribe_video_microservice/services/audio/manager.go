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

type AudioManagerInterface interface {
	ExtractAudioFromLocal(videoFile string, outputAudio string) (string, error)
	LoadAudioDataFromLocal(audioFile string) (*audio.IntBuffer, error)
	ChunkAudio(mainAudioPath string, chunksPath string, videoMetadata VideoTranscriptionReq, chunkDuration float64) error
}

type VideoTranscriptionReq struct {
	VideoId       int    `json:"videoId"`
	Language      string `json:"videoLanguage"`
	CorrelationId string `json:"correlationId"`
}

type AudioManager struct {
	rabbitmq rabbitmq.RabbitMQInterface
}

func NewAudioManager(rmq rabbitmq.RabbitMQInterface) AudioManagerInterface {
	return &AudioManager{
		rabbitmq: rmq,
	}
}

type AudioChunk struct {
	CorrelationId string
	VideoID       int
	ChunkID       int
	ChunkPath     string
	TotalChunk    int
	Lang          string
}

func (a *AudioManager) whiteNoise() []int {
	whiteNoiseArray := make([]int, WHITE_NOISE_DURATION*SAMPLE_RATE)
	for i := 0; i < len(whiteNoiseArray); i++ {
		whiteNoiseArray[i] = 0
	}
	return whiteNoiseArray
}

// Extract audio from video using FFmpeg
func (a *AudioManager) ExtractAudioFromLocal(videoFile string, outputAudio string) (string, error) {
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

func (a *AudioManager) LoadAudioDataFromLocal(audioFile string) (*audio.IntBuffer, error) {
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

// chunk audio on silent moment, add white noise in start and end
// call save method for each chunk
func (a *AudioManager) ChunkAudio(mainAudioPath string, chunksPath string, videoMetadata VideoTranscriptionReq, chunkDuration float64) error {
	buf, err := a.LoadAudioDataFromLocal(mainAudioPath)
	if err != nil {
		return fmt.Errorf("error loading audio data: %v", err)
	}

	silenceThreshold := a.calculateThresholdSilence(buf, SAMPLE_RATE)
	silenceDuration := 0.25
	white := a.whiteNoise()

	samplesPerChunk := int(chunkDuration * float64(SAMPLE_RATE))
	log.Println("Samples per chunk: ", samplesPerChunk, "bufer length: ", len(buf.Data))
	samplesPerSilence := int(silenceDuration * float64(SAMPLE_RATE))
	totalChunks := len(buf.Data) / samplesPerChunk
	if totalChunks == 0 {
		totalChunks = 1
	}
	currentChunk := &audio.IntBuffer{}
	silenceChunk := &audio.IntBuffer{}
	chunkId := 0

	for i := 0; i < len(buf.Data); i++ {
		if len(currentChunk.Data) < samplesPerChunk {
			currentChunk.Data = append(currentChunk.Data, buf.Data[i])
			continue
		}

		if a.isSilent(buf.Data[i], silenceThreshold) {
			silenceChunk.Data = append(silenceChunk.Data, buf.Data[i])
			if len(silenceChunk.Data) >= samplesPerSilence {
				currentChunk.Data = append(white, currentChunk.Data...)
				currentChunk.Data = append(currentChunk.Data, white...)
				chunkId++
				a.saveChunk(chunksPath, currentChunk, videoMetadata.VideoId, chunkId, videoMetadata.Language, totalChunks, videoMetadata.CorrelationId)
				currentChunk = &audio.IntBuffer{}
				silenceChunk = &audio.IntBuffer{}
			}
		} else {
			if len(silenceChunk.Data) > 0 {
				currentChunk.Data = append(currentChunk.Data, silenceChunk.Data...)
				silenceChunk = &audio.IntBuffer{}
			}
			currentChunk.Data = append(currentChunk.Data, buf.Data[i])
		}
	}

	// Add the final chunk if it exists
	if len(currentChunk.Data) > SAMPLE_RATE {
		chunkId++
		currentChunk.Data = append(white, currentChunk.Data...)
		currentChunk.Data = append(currentChunk.Data, white...)
		a.saveChunk(chunksPath, currentChunk, videoMetadata.VideoId, chunkId, videoMetadata.Language, totalChunks, videoMetadata.CorrelationId)
	}
	return nil
}

func (a *AudioManager) isSilent(sample int, silenceThreshold int) bool {
	return math.Abs(float64(sample)) < float64(silenceThreshold)
}

// Save chunk to disk
// AND publish chunk to RabbitMQ
func (a *AudioManager) saveChunk(chunksPath string, chunk *audio.IntBuffer, videoId int, chunkId int, lang string, totalChunk int, correlationId string) {
	filename := fmt.Sprintf("%s/%d-chunk-%d.wav", chunksPath, videoId, chunkId)

	chunk.Format = &audio.Format{
		NumChannels: 1,
		SampleRate:  SAMPLE_RATE,
	}
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Error creating chunk file: %v", err)
	}
	defer file.Close()

	encoder := wav.NewEncoder(file, SAMPLE_RATE, 16, 1, 1)
	if err := encoder.Write(chunk); err != nil {
		log.Printf("Error writing chunk file: %v", err)
	}
	if err := encoder.Close(); err != nil {
		log.Printf("Error closing chunk file: %v", err)
	}

	a.publishChunkToRabbitMQ(&AudioChunk{
		CorrelationId: correlationId,
		VideoID:       videoId,
		ChunkPath:     filename,
		ChunkID:       chunkId,
		TotalChunk:    totalChunk,
		Lang:          lang,
	})
}

func (a *AudioManager) calculateRMS(audioBuffer *audio.IntBuffer, start int, end int) float64 {
	sum := 0
	for i := start; i < end; i++ {
		sum += audioBuffer.Data[i] * audioBuffer.Data[i]
	}
	return math.Sqrt(float64(sum) / float64(end-start))
}

func (a *AudioManager) calculateThresholdSilence(audioBuffer *audio.IntBuffer, sampleRate int) int {
	frameSize := int(float64(sampleRate) * FRAME_SIZE) // 20ms
	maxEnergy := 0.0
	// Calculate RMS of the audio buffer
	for i := 0; i < len(audioBuffer.Data)/frameSize; i++ {
		start := i * frameSize
		end := start + frameSize
		if end > len(audioBuffer.Data) {
			end = len(audioBuffer.Data)
		}
		rms := a.calculateRMS(audioBuffer, start, end)
		if maxEnergy < rms {
			maxEnergy = rms
		}
	}
	return int(maxEnergy * 0.1)
}

func (a *AudioManager) publishChunkToRabbitMQ(chunk *AudioChunk) error {
	log.Printf("Publishing chunk %d to RabbitMQ audio_chunk_queue", chunk.ChunkID)
	msg, err := json.Marshal(chunk)
	if err != nil {
		log.Printf("Error marshalling chunk: %v", err)
		return err
	}
	return a.rabbitmq.Publisher(string(msg), os.Getenv("audio_chunk_queue"))
}
