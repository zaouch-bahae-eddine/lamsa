package main

import (
	"bytes"
	"edit_video_microservice/config"
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"fmt"
	"log"
	"os"
	"os/exec"
)

const VIDEO_DIR = "tmp/videos"
const OUTPUT_DIR = "tmp/output"

func TestAddSubtitles(videoId int) error {
	// import env variables
	config.ImportEnv()

	// db connection
	db, err := db.NewPostgresDB(os.Getenv("psqlInfo"))
	if err != nil {
		log.Fatal(err)
	}
	videoRepo := repository.NewVideoRepo(db)
	// transcriptionRepo := repository.NewTranscriptionRepo(db)

	video, err := videoRepo.GetVideoById(videoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	// // Get the transcriptions of the video
	// transcriptions, err := transcriptionRepo.GetTranscriptions(videoId)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// 	return err
	// }

	// // format the transcriptions
	// fontFace, err := textManager.LoadFont("AR/ttf/FrutigerLTArabic-75Black.ttf", 16)
	// if err != nil {
	// 	log.Printf("Error loading font: %v\n", err)
	// 	return err
	// }
	// formatedTranscriptions := textManager.NewSegment(transcriptions).Sementation(220, fontFace, true)

	// // enimate video
	// // Create frame configuration
	// frame := animationManager.Rectangle{
	// 	TopLeft:     animationManager.Point{X: 100, Y: 100},
	// 	BottomRight: animationManager.Point{X: 1820, Y: 980},
	// 	Color:       color.RGBA{0, 0, 0, 192},
	// 	Padding:     20,
	// 	BorderWidth: 2,
	// 	BorderColor: color.RGBA{255, 255, 255, 255},
	// 	Opacity:     192,
	// }

	// // Create font configuration
	// fontOpts := animationManager.FontOptions{
	// 	Size:        48,
	// 	Color:       color.RGBA{255, 255, 255, 255},
	// 	Family:      "Arial",
	// 	Orientation: "ltr",
	// 	LineSpacing: 1.2,
	// 	WordSpacing: 0.2,
	// 	Bold:        true,
	// 	BorderSize:  2,
	// 	BorderColor: color.RGBA{0, 0, 0, 255},
	// 	ShadowSize:  1,
	// 	ShadowColor: color.RGBA{0, 0, 0, 128},
	// }
	//manager := animationManager.NewAnimationManager(frame, fontOpts, animationManager.TextReveal)

	outputVideoName := video.AwsKey[:len(video.AwsKey)-4] + "_edited" + video.AwsKey[len(video.AwsKey)-4:]
	editedVideoPath := fmt.Sprintf("%s/%s", OUTPUT_DIR, outputVideoName)
	log.Printf("Edited video path: %s\n", editedVideoPath)

	videoPath := fmt.Sprintf("%s/%s", VIDEO_DIR, video.AwsKey)
	assFile := fmt.Sprintf("%s/%s", OUTPUT_DIR, "subtitles.ass")
	cmd := exec.Command("ffmpeg",
		"-i", videoPath,
		"-vf", fmt.Sprintf("ass='%s'", assFile),
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "23",
		"-c:a", "copy",
		"-movflags", "+faststart",
		"-y",
		editedVideoPath,
	)

	// Capture command output
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		log.Printf("FFmpeg error output:\n%s", stderr.String())
		return fmt.Errorf("error rendering video: %v", err)
	}

	// // Use the manager to add subtitles
	// err = manager.AddSubtitlesToVideo(
	// 	videoPath,
	// 	editedVideoPath,
	// 	formatedTranscriptions,
	// 	fontFace,
	// )
	// if err != nil {
	// 	log.Fatal(err)
	// }

	return nil
}

func main() {
	err := TestAddSubtitles(39)
	if err != nil {
		fmt.Println("Error:", err)
	}

}
