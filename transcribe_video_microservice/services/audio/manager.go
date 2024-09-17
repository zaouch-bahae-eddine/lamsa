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

func ChunckAudio(buf *audio.IntBuffer, sampleRate int, chunckDuration float64, silenceThreshold int, silenceDuration float64) {
    samplesPerChunck := int(chunckDuration * float64(sampleRate))
	samplesPerSilence := int(silenceDuration * float64(sampleRate))
    currentChunck := &audio.IntBuffer{}
	silenceChunck := &audio.IntBuffer{}

    for i := 0; i < len(buf.Data); i++ {
        currentChunck.Data = append(currentChunck.Data, buf.Data[i])
        if len(currentChunck.Data) >= samplesPerChunck {
			// log.Printf("Chunck length: %d", buf.Data[i])
            if isSilent(buf.Data[i], silenceThreshold) {
				silenceChunck.Data = append(silenceChunck.Data, buf.Data[i])
				if len(silenceChunck.Data) >= samplesPerSilence {
					log.Printf("Silence length: %d", len(currentChunck.Data))
					saveChunck(currentChunck, sampleRate)
					currentChunck = &audio.IntBuffer{}
					silenceChunck = &audio.IntBuffer{}
				}
            } else if len(silenceChunck.Data) > 0 {
				silenceChunck = &audio.IntBuffer{}
			}
        }
    }

    // Add the final chunck if it exists
    if len(currentChunck.Data) > 0 {
		saveChunck(currentChunck, sampleRate)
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

func saveChunck(chunck *audio.IntBuffer, sampleRate int) {
	filename := fmt.Sprintf("./tmp/labo/a/shancks/chunck-%d.wav", time.Now().UnixNano())
    chunck.Format = &audio.Format{
        NumChannels: 1,
        SampleRate: sampleRate,
    }
	file, err := os.Create(filename)
	if err != nil {
		log.Printf("Error creating chunck file: %v", err)
	}
	defer file.Close()

	encoder := wav.NewEncoder(file, 44100, 16, 1, 1)
	if err := encoder.Write(chunck); err != nil {
		log.Printf("Error writing chunck file: %v", err)
	}
	if err := encoder.Close(); err != nil {
		log.Printf("Error closing chunck file: %v", err)
	}
}
