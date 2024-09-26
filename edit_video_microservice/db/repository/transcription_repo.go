package repository

import (
	"database/sql"
	"edit_video_microservice/db/model"
	"edit_video_microservice/service/textSegmentation"
	"encoding/json"
	"log"
)

type TranscriptionRepo interface {
	Create(transcription *model.Transcription) error
	GetTranscriptions(videoID int) ([]textSegmentation.SimpleSegment, error)
	PrintTokens(transcription []textSegmentation.SimpleSegment)
}

type transcriptionRepo struct {
	db *sql.DB
}

func NewTranscriptionRepo(db *sql.DB) TranscriptionRepo {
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

// Get all transcriptions for a video
// func (t *transcriptionRepo) GetTranscriptions(videoID int) ([]model.Transcription, error) {
func (t *transcriptionRepo) GetTranscriptions(videoID int) ([]textSegmentation.SimpleSegment, error) {
	query := `SELECT id, video_id, chunk_id, transcript, lang FROM transcriptions WHERE video_id = $1 ORDER BY chunk_id ASC`
	rows, err := t.db.Query(query, videoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transcriptions []model.Transcription
	var data []textSegmentation.SimpleSegment
	endTime := 0
	for rows.Next() {
		var tr model.Transcription
		var rawTranscript []byte
		err := rows.Scan(&tr.ID, &tr.VideoID, &tr.ChunkID, &rawTranscript, &tr.Lang)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(rawTranscript, &tr.Transcript)
		if err != nil {
			return nil, err
		}

		data = append(data, textSegmentation.ProcessSegments(tr.Transcript, textSegmentation.SimpleSegment{}, &endTime)...)
		transcriptions = append(transcriptions, tr)
	}
	log.Println("Transcription: ", data)

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// TODO - save data to cache
	return data, nil
}

// for debugging
func (r *transcriptionRepo) PrintTokens(transcription []textSegmentation.SimpleSegment) {
	for _, data := range transcription {
		log.Print("Token: ", data.Text)
		log.Print("Start: ", data.StartTime)
		log.Print("End: ", data.EndTime)
	}
}
