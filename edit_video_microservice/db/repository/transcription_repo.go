package repository

import (
	"database/sql"
	"edit_video_microservice/db/model"
	"encoding/json"
)

type TranscriptionRepoInterface interface {
	Create(transcription *model.Transcription) error
	GetTranscriptions(videoID int) ([]model.Transcription, error)
	// PrintTokens(transcription []textManager.SimpleSegment)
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

// Get all transcriptions for a video
func (t *transcriptionRepo) GetTranscriptions(videoID int) ([]model.Transcription, error) {
	query := `SELECT id, video_id, chunk_id, transcript, lang FROM transcriptions WHERE video_id = $1 ORDER BY chunk_id ASC`
	rows, err := t.db.Query(query, videoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transcriptions []model.Transcription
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

		transcriptions = append(transcriptions, tr)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	// TODO - save data to cache
	return transcriptions, nil
}

// for debugging
// func (r *transcriptionRepo) PrintTokens(transcription []textSegmentation.SimpleSegment) {
// 	for _, data := range transcription {
// 		log.Print("Token: ", data.Text)
// 		log.Print("Start: ", data.StartTime)
// 		log.Print("End: ", data.EndTime)
// 	}
// }
