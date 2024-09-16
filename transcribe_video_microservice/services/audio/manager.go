package audio

import (
	"fmt"
    "log"
    "os/exec"
	"github.com/go-audio/wav"
	"github.com/go-audio/audio"
	"os"
	"bytes"
	"time"
	// "path/filepath"
)

// Extract audio from video using FFmpeg
func ExtractAudioFromLocal(videoFile string, outputAudio string) (string, error) {
	var stderr bytes.Buffer

	cmd := exec.Command("ffmpeg", "-i", videoFile, "-ac", "1", "-vn", "-ar", "44100", "-sample_fmt", "s16", outputAudio)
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

func ChunkAudio(buf *audio.IntBuffer, sampleRate int, chunkDuration float64, silenceThreshold int, silenceDuration float64) {
    samplesPerChunk := int(chunkDuration * float64(sampleRate))
	samplesPerSilence := int(silenceDuration * float64(sampleRate))
    currentChunk := &audio.IntBuffer{}
	silenceChunk := &audio.IntBuffer{}

    for i := 0; i < len(buf.Data); i++ {
        currentChunk.Data = append(currentChunk.Data, buf.Data[i])
        if len(currentChunk.Data) >= samplesPerChunk {
			// log.Printf("Chunk length: %d", buf.Data[i])
            if isSilent(buf.Data[i], silenceThreshold) {
				silenceChunk.Data = append(silenceChunk.Data, buf.Data[i])
				if len(silenceChunk.Data) >= samplesPerSilence {
					log.Printf("Silence length: %d", len(currentChunk.Data))
					saveChunck(currentChunk)
					currentChunk = &audio.IntBuffer{}
					silenceChunk = &audio.IntBuffer{}
				}
            } else if len(silenceChunk.Data) > 0 {
				silenceChunk = &audio.IntBuffer{}
			}
        }
    }

    // Add the final chunk if it exists
    if len(currentChunk.Data) > 0 {
		saveChunck(currentChunk)
    }
}

func isSilent(sample int, silenceThreshold int) bool {
	return abs(sample) < silenceThreshold
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func saveChunck(chunk *audio.IntBuffer) {
	// create process for chunk
	log.Printf("Chunk length: %d", len(chunk.Data))
	filename := fmt.Sprintf("./tmp/labo/a/shancks/chunk-%d.wav", time.Now().UnixNano())
	// if err := os.MkdirAll(filepath.Dir(filename), os.ModePerm); err != nil {
	// 	log.Fatalf("Error creating chunk directory: %v", err)
	// }
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Error creating chunk file: %v", err)
	}
	defer file.Close()

	encoder := wav.NewEncoder(file, 44100, 16, 1, 1)
	if err := encoder.Write(chunk); err != nil {
		log.Printf("Error writing chunk file: %v", err)
	}
	if err := encoder.Close(); err != nil {
		log.Printf("Error closing chunk file: %v", err)
	}
}
