package controllers

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"os"

	"edit_video_microservice/db/repository"
	"edit_video_microservice/services/animationManager"
	"edit_video_microservice/services/minio"
	"edit_video_microservice/services/rabbitmq"
	"edit_video_microservice/services/textManager"
)

type EditVideoControllerInterface interface {
	EditVideo()
}

type EditVideoController struct {
	rabbitmq          rabbitmq.RabbitMQInterface
	minio             minio.MinioServiceInterface
	repotranscription repository.TranscriptionRepo
}

func NewEditVideoController(rmq rabbitmq.RabbitMQInterface, minioService minio.MinioServiceInterface, videoRepo repository.VideoRepoInterface, transcriptionRepo repository.TranscriptionRepoInterface) EditVideoControllerInterface {
	return &EditVideoController{
		rabbitmq:          rmq,
		minio:             minioService,
		repotranscription: transcriptionRepo,
	}
}

func (e *EditVideoController) EditVideo() {
	err := e.rabbitmq.ConnectToQueue()
	if err != nil {
		//log error
		log.Printf("error: %v", err)
	}
	defer e.rabbitmq.Close()

	e.rabbitmq.Consume(e.processEditVideo, os.Getenv("edit_video_queue"), 10, 0)
}

func (e *EditVideoController) processEditVideo(msg []byte) error {
	log.Println("Processing edit video")
	var editVideoReq EditVideoReqT
	err := json.Unmarshal(msg, &editVideoReq)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	// Get the transcriptions of the video
	transcriptions, err := e.repotranscription.GetTranscriptions(editVideoReq.VideoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	fontFace, err := textManager.LoadFont("AR/ttf/FrutigerLTArabic-75Black.ttf", 16)
	if err != nil {
		log.Printf("Error loading font: %v\n", err)
		return err
	}
	// format the transcriptions
	formatedTranscriptions := textManager.NewSegment(transcriptions).Sementation()

	// enimate video
	animation := animationManager.NewAninmationManager(
		animationManager.Rectangle{
			TopLeft:     animationManager.Point{X: 180, Y: 100},
			BottomRight: animationManager.Point{X: 400, Y: 0},
			Color:       color.RGBA{R: 20, G: 20, B: 220, A: 255},
		},
		animationManager.FontOptions{
			Color:       color.RGBA{R: 255, G: 0, B: 0, A: 255},
			Orientation: "rtl",
			LineSpacing: 1.5,
			WordSpacing: 1,
		},
	)
	if err := animation.AddSubtitlesToVideo("./tmp/video.mp4", "./tmp/output_video_with_subtitles.mp4", formatedTranscriptions, fontFace); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return err
	}
}
