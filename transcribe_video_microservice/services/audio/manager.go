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

// Chunk the audio into 30-second segments (with optional silence detection)
func ChunkAudio(inputAudio string, chunkPattern string) error {
    cmd := exec.Command("ffmpeg", "-i", inputAudio, "-f", "segment", "-segment_time", "30", "-c", "copy", chunkPattern)
    err := cmd.Run()
    if err != nil {
        log.Fatalf("Error chunking audio: %v", err)
        return err
    }
    log.Printf("Audio chunked successfully: %s", chunkPattern)
    return nil
}
