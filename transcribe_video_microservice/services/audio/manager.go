package audioService

import (
    "log"
    "os/exec"
)

// Extract audio from video using FFmpeg
func ExtractAudio(videoFile string, outputAudio string) error {
    cmd := exec.Command("ffmpeg", "-i", videoFile, "-vn", "-acodec", "copy", outputAudio)
    err := cmd.Run()
    if err != nil {
        log.Fatalf("Error extracting audio: %v", err)
        return err
    }
    log.Printf("Audio extracted successfully: %s", outputAudio)
    return nil
}



func chanckAudio(audioData []byte, threshold float64, silenceTime time.Duration, chunckSize time.Duration, sampleSize int) error {
	sampleSize := 2                // Assuming 16-bit PCM (2 bytes per sample)
	bytesPerSecond := sampleRate * sampleSize
	chunkBytes := int(chunkSize.Seconds()) * bytesPerSecond
	silenceBytes := int(silenceTime.Seconds()) * bytesPerSecond

	var currentChunk []byte
	var chunkStart int
	var silenceDuration int
	reader := bytes.NewReader(audioData)
	buffer := make([]byte, sampleSize)
    
    for {
		_, err := reader.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
    }

}