package main

import (
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"edit_video_microservice/service/animationManager"
	"edit_video_microservice/service/textManager"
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

	fontFace, err := textManager.LoadFont("AR/ttf/Hamdy-V2-Bold.ttf", 16)
	if err != nil {
		log.Printf("Error loading font: %v\n", err)
		return
	}

	var segments []textManager.LineSegment
	endTime := 0
	for _, t := range data {
		segments = append(segments, textManager.Lines(3, t.Transcript, &endTime, 220, fontFace, true)...)
	}

	animation := animationManager.NewAninmationManager(
		animationManager.Rectangle{
			TopLeft:     image.Point{X: 180, Y: 100},
			BottomRight: image.Point{X: 400, Y: 100},
			Color:       color.RGBA{R: 20, G: 20, B: 220, A: 255},
		},
		animationManager.FontOptions{
			Color:       color.RGBA{R: 255, G: 0, B: 0, A: 255},
			Orientation: "ltr",
			LineSpacing: 1.5,
		},
	)

	if err := animation.AddSubtitlesToVideo("./tmp/video.mp4", "./tmp/output_video_with_subtitles.mp4", segments, fontFace); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return
	}
}
