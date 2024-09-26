package textSegmentation

import (
	"edit_video_microservice/db/model"
	"log"
)

type Segment interface {
	ProcessSegment(data model.TranscriptionData, endTime *int) Segment
}

type SimpleSegment struct {
	StartTime int
	EndTime   int
	Text      string
}

type FeedSegment struct{}

func (s SimpleSegment) ProcessSegment(data model.TranscriptionData, endTime *int) Segment {
	if !data.IsFinal {
		return nil
	}
	startTime := *endTime + data.Speech.Tokens[0].Start
	*endTime = *endTime + data.Speech.Tokens[len(data.Speech.Tokens)-1].End
	return SimpleSegment{
		StartTime: startTime,
		EndTime:   *endTime,
		Text:      data.Text,
	}
}

func (f FeedSegment) ProcessSegment(data model.TranscriptionData, endTime *int) Segment {
	log.Print("Processing FeedSegment")
	// Implement FeedSegment processing logic here
	return FeedSegment{}
}

func ProcessSegments[S Segment](transcriptData []model.TranscriptionData, segmentType S, endTime *int) []S {
	var segments []S

	for _, data := range transcriptData {
		if segment := segmentType.ProcessSegment(data, endTime); segment != nil {
			segments = append(segments, segment.(S))
		}
	}

	return segments
}
