package model

type Transcription struct {
	ID         int
	VideoID    int
	ChunkID    int
	Transcript []TranscriptionData
	Lang       string
}

type TranscriptionData struct {
	Speech struct {
		Confidence float64 `json:"confidence"`
		Tokens     []struct {
			Confidence float64 `json:"confidence"`
			Start      int     `json:"start"`
			End        int     `json:"end"`
			Token      string  `json:"token"`
		} `json:"tokens"`
	} `json:"speech"`
	Text    string `json:"text"`
	Type    string `json:"type"`
	IsFinal bool   `json:"is_final"`
}
