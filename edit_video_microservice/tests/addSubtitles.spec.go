package main

import (
	"edit_video_microservice/config"
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"edit_video_microservice/services/animationManager"
	"edit_video_microservice/services/textManager"
	"fmt"
	"image/color"
	"log"
	"os"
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
	transcriptionRepo := repository.NewTranscriptionRepo(db)

	video, err := videoRepo.GetVideoById(videoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	// Get the transcriptions of the video
	transcriptions, err := transcriptionRepo.GetTranscriptions(videoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	// format the transcriptions
	fontFace, err := textManager.LoadFont("AR/ttf/FrutigerLTArabic-75Black.ttf", 16)
	if err != nil {
		log.Printf("Error loading font: %v\n", err)
		return err
	}
	formatedTranscriptions := textManager.NewSegment(transcriptions).Sementation(220, fontFace, true)

	// enimate video
	animation := animationManager.NewAninmationManager(
		animationManager.Rectangle{
			TopLeft:     animationManager.Point{X: 0, Y: 100},
			BottomRight: animationManager.Point{X: 200, Y: 0},
			Color:       color.RGBA{R: 20, G: 20, B: 220, A: 255},
		},
		animationManager.FontOptions{
			Color:       color.RGBA{R: 255, G: 0, B: 0, A: 255},
			Orientation: "rtl",
			LineSpacing: 1.5,
			WordSpacing: 1,
		},
	)

	outputVideoName := video.AwsKey[:len(video.AwsKey)-4] + "_edited" + video.AwsKey[len(video.AwsKey)-4:]
	editedVideoPath := fmt.Sprintf("%s/%s", OUTPUT_DIR, outputVideoName)
	log.Printf("Edited video path: %s\n", editedVideoPath)

	videoPath := fmt.Sprintf("%s/%s", VIDEO_DIR, video.AwsKey)
	if err := animation.AddSubtitlesToVideo(videoPath, editedVideoPath, formatedTranscriptions, fontFace); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return err
	}
	return nil
}

func main() {
	err := TestAddSubtitles(39)
	if err != nil {
		fmt.Println("Error:", err)
	}
}
