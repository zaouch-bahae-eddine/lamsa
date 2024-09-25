package model

import "encoding/json"

type Transcription struct {
	ID         int
	VideoID    int
	ChunkID    int
	Transcript json.RawMessage
	Lang       string
}
