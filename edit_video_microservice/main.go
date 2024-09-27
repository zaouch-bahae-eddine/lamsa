package main

import (
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"edit_video_microservice/service/animation"
	"log"
)

func main() {

	db, err := db.NewPostgresDB("host=localhost port=5432 user=postgres password=password dbname=app_db sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.NewTranscriptionRepo(db)

	data, err := repo.GetTranscriptions(1)
	if err != nil {
		log.Fatal(err)
	}

	if err := animation.AddSubtitlesToVideo("./tmp/video.mp4", "./tmp/output_video_with_subtitles.mp4", data, "./fonts/AR/El_Messiri/ElMessiri-Regular.ttf"); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return
	}
}
