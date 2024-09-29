package main

import (
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"edit_video_microservice/service/animation"
	"image"
	"image/color"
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

	if err := animation.AddSubtitlesToVideo("./tmp/video.mp4", "./tmp/output_video_with_subtitles.mp4", data, animation.TextOptions{
		Frame: animation.Rectangle{
			TopLeft:     image.Point{X: 160, Y: 90},
			BottomRight: image.Point{X: 480, Y: 270},
			Color:       color.RGBA{R: 154, G: 20, B: 20, A: 255},
		},
		Font: animation.FontOptions{
			Size:   14,
			Color:  color.RGBA{R: 0, G: 0, B: 0, A: 255},
			Family: "AR/El_Messiri/ElMessiri-Bold.ttf",
		},
	}); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return
	}
}
