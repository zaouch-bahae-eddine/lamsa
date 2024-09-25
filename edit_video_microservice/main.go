package main

import (
	"edit_video_microservice/db"
	"edit_video_microservice/db/repository"
	"fmt"
	"log"
)

func main() {
	fmt.Println("Hello, World!")

	db, err := db.NewPostgresDB("host=localhost port=5432 user=postgres password=password dbname=app_db sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	repo := repository.NewTranscriptionRepo(db)

	data, err := repo.GetTranscriptions(1)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Data: %v", data)
}
