package repository

import (
	"database/sql"
	"transcribe_video_microservice/db/model"
)

type TranscriptionRepoInterface interface {
	Create(transcription *model.Transcription) error
}

type transcriptionRepo struct {
	db *sql.DB
}

func NewTranscriptionRepo(db *sql.DB) TranscriptionRepoInterface {
	return &transcriptionRepo{db: db}
}

// Create implements TranscriptionRepo.
func (t *transcriptionRepo) Create(transcription *model.Transcription) error {
	query := `INSERT INTO transcriptions (video_id,chunk_id, transcript, lang) VALUES ($1, $2, $3, $4)`
	_, err := t.db.Exec(query, transcription.VideoID, transcription.ChunkID, transcription.Transcript, transcription.Lang)
	if err != nil {
		return err
	}
	return nil
}
