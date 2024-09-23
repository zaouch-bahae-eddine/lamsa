package model

type Transcription struct {
	ID         int    `json:"id"`
	VideoID    int    `json:"video_id"`
	ChunkID    int    `json:"chunk_id"`
	Transcript string `json:"transcript"`
	Lang       string `json:"lang"`
}
