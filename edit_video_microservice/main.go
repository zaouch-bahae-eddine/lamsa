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

	fontFace, err := textManager.LoadFont("AR/ttf/FrutigerLTArabic-75Black.ttf", 16)
	if err != nil {
		log.Printf("Error loading font: %v\n", err)
		return
	}

	var segments []textManager.LineSegment
	endTime := 0
	segments = textManager.Sementation(data, &endTime, 220, fontFace, true)
	log.Printf("Segments: %v\n", segments)
	animation := animationManager.NewAninmationManager(
		animationManager.Rectangle{
			TopLeft:     image.Point{X: 180, Y: 100},
			BottomRight: image.Point{X: 400, Y: 100},
			Color:       color.RGBA{R: 20, G: 20, B: 220, A: 255},
		},
		animationManager.FontOptions{
			Color:       color.RGBA{R: 255, G: 0, B: 0, A: 255},
			Orientation: "rtl",
			LineSpacing: 1.5,
			WordSpacing: 0,
		},
	)

	if err := animation.AddSubtitlesToVideo("./tmp/video.mp4", "./tmp/output_video_with_subtitles.mp4", segments, fontFace); err != nil {
		log.Printf("Error adding subtitles to video: %v\n", err)
		return
	}
}
