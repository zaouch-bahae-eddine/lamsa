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

const VIDEO_DIR = "tmp/videos"
const OUTPUT_DIR = "tmp/output"

type EditVideoControllerInterface interface {
	EditVideo()
}

type EditVideoController struct {
	rabbitmq          rabbitmq.RabbitMQInterface
	minio             minio.MinioServiceInterface
	transcriptionRepo repository.TranscriptionRepoInterface
	videoRepo         repository.VideoRepoInterface
}

type MsgEditingQueue struct {
	CorrelationId string
	VideoId       int
}

type EditedVideo struct {
	CorrelationId string
	VideoId       int
	Url           string
}

func NewEditVideoController(rmq rabbitmq.RabbitMQInterface, minioService minio.MinioServiceInterface, videoRepo repository.VideoRepoInterface, transcriptionRepo repository.TranscriptionRepoInterface) EditVideoControllerInterface {
	return &EditVideoController{
		rabbitmq:          rmq,
		minio:             minioService,
		transcriptionRepo: transcriptionRepo,
		videoRepo:         videoRepo,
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
	var editVideoReq MsgEditingQueue
	err := json.Unmarshal(msg, &editVideoReq)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	// Get the transcriptions of the video
	transcriptions, err := e.transcriptionRepo.GetTranscriptions(editVideoReq.VideoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}
	video, err := e.videoRepo.GetVideoById(editVideoReq.VideoId)

	fontFace, err := textManager.LoadFont("AR/ttf/FrutigerLTArabic-75Black.ttf", 16)
	if err != nil {
		log.Printf("Error loading font: %v\n", err)
		return err
	}

	// format the transcriptions
	formatedTranscriptions := textManager.NewSegment(transcriptions).Sementation(220, fontFace, true)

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

	// get video from minio
	videoPath := fmt.Sprintf("%s/%s", VIDEO_DIR, video.AwsKey)
	err = e.minio.DownloadFileFromMinIO(os.Getenv("MEDIA_BUCKET"), video.AwsKey, videoPath)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	outputVideoName := video.AwsKey[:len(video.AwsKey)-4] + "_edited" + video.AwsKey[len(video.AwsKey)-4:]
	editedVideoPath := fmt.Sprintf("%s/%s", OUTPUT_DIR, outputVideoName)
	if err := animation.AddSubtitlesToVideo(videoPath, editedVideoPath, formatedTranscriptions, fontFace); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return err
	}

	// upload edited video to minio
	videoMsg := EditedVideo{
		CorrelationId: editVideoReq.CorrelationId,
		VideoId:       editVideoReq.VideoId,
		Url:           editedVideoPath,
	}
	videoMsgEncoded, err := json.Marshal(videoMsg)
	e.minio.UploadFileToMinIO(os.Getenv("MEDIA_BUCKET"), editedVideoPath, outputVideoName)
	e.rabbitmq.Publisher(string(videoMsgEncoded), os.Getenv("transcription_results_queue"))
}
