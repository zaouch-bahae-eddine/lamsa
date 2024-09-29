package textSegmentation

import (
	"edit_video_microservice/db/model"
	"log"
	"strings"
)

type Segment interface {
	ProcessSegment(data model.TranscriptionData, endTime *int) []SimpleSegment
}

type SimpleSegment struct {
	StartTime int
	EndTime   int
	Text      string
}

type FeedSegment struct{}

func (s SimpleSegment) ProcessSegment(data model.TranscriptionData, endTime *int) []SimpleSegment {
	if !data.IsFinal {
		return nil
	}

	var segments []SimpleSegment
	sentences := strings.Split(data.Text, ".")
	sentencesLen := len(sentences)
	nextStartIndex := 0
	for _, sentence := range sentences {
		if sentence == "" {
			continue
		}
		words := strings.Split(sentence, " ")
		lastWord := words[len(words)-1]
		if sentencesLen > 1 || (sentencesLen == 1 && data.Text != sentence) {
			lastWord += "."
		}
		for index, token := range data.Speech.Tokens[nextStartIndex:] {
			if token.Token == lastWord {
				end := *endTime + token.End
				segments = append(segments, SimpleSegment{
					StartTime: *endTime + data.Speech.Tokens[nextStartIndex].Start,
					EndTime:   end,
					Text:      sentence,
				})
				nextStartIndex = index + 1
			}
		}
	}
	return segments
}

func (f FeedSegment) ProcessSegment(data model.TranscriptionData, endTime *int) []Segment {
	log.Print("Processing FeedSegment")
	// Implement FeedSegment processing logic here
	return []Segment{}
}

func ProcessSegments(transcriptData []model.TranscriptionData, endTime *int) []SimpleSegment {
	var segments []SimpleSegment

	for _, data := range transcriptData {
		if segment := (SimpleSegment{}).ProcessSegment(data, endTime); segment != nil {
			segments = append(segments, segment...)
		}
	}
	*endTime += transcriptData[len(transcriptData)-1].Speech.Tokens[len(transcriptData[len(transcriptData)-1].Speech.Tokens)-1].End

	return segments
}
