package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"transcribe_video_microservice/db/repository"
	"transcribe_video_microservice/services/audio"
	"transcribe_video_microservice/services/minio"
	"transcribe_video_microservice/services/rabbitmq"
)

const CHUNKS_DIR = "tmp/audios"
const VIDEO_DIR = "tmp/videos"

type AudioControllerInterface interface {
	VideoToChunkedAudios()
}

type AudioController struct {
	rabbitmq     rabbitmq.RabbitMQInterface
	videoRep     repository.VideoRepoInterface
	minio        minio.MinioServiceInterface
	audioService audio.AudioManagerInterface
}

type VideoTranscriptionReq struct {
	corelationId int
	videoId      int
	language     string
}

func NewAudioController(rmq rabbitmq.RabbitMQInterface, videoRepo repository.VideoRepoInterface, minioService minio.MinioServiceInterface) AudioControllerInterface {
	return &AudioController{
		rabbitmq:     rmq,
		videoRep:     videoRepo,
		minio:        minioService,
		audioService: audio.NewAudioManager(rmq),
	}
}

func (a *AudioController) VideoToChunkedAudios() {
	//Listen to the queue orchester_req_video_transcribe_queue
	err := a.rabbitmq.ConnectToQueue()
	if err != nil {
		//log error
		log.Printf("error: %v", err)
	}
	defer a.rabbitmq.Close()

	a.rabbitmq.Consume(a.ChunkProcess, "orchester_req_video_transcribe_queue", 10, 0)
}

func (a *AudioController) ChunkProcess(msg []byte) error {
	var reqData VideoTranscriptionReq
	err := json.Unmarshal([]byte(msg), &reqData)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	video, err := a.videoRep.GetVideoById(reqData.videoId)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	//Get the video from the s3 bucket
	videoPath := fmt.Sprintf("%s/%s", VIDEO_DIR, video.AwsKey)
	err = a.minio.DownloadFileFromMinIO(os.Getenv("MEDIA_BUCKET"), video.AwsKey, videoPath)
	if err != nil {
		fmt.Println("Error:", err)
		return err
	}

	//Convert the video to audio
	mainAudioPath := videoPath + ".wav"
	_, err = a.audioService.ExtractAudioFromLocal(videoPath, mainAudioPath)
	if err != nil {
		return fmt.Errorf("Extracting audio error:", err)
	}

	//Chunk the audio into 4 minutes
	// save file locally
	// publish the audio chunks to the queue audio_chunk_queue
	err = a.audioService.ChunkAudio(mainAudioPath, CHUNKS_DIR, video.ID, 60*4)
	if err != nil {
		return fmt.Errorf("Chunking audio error:", err)
	}

	return nil
}
