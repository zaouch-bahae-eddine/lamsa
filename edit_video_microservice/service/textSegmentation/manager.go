package textSegmentation

import (
	"edit_video_microservice/db/model"
	"log"
	"strings"
)

type Segment interface {
	Sentences(data model.TranscriptionData, endTime *int) []SimpleSegment
}

type SimpleSegment struct {
	StartTime int
	EndTime   int
	Text      string
}

type WordsSegment struct {
	StartTime int
	EndTime   int
	Text      string
	Words     []SimpleSegment
}

type FeedSegment struct{}

func (s SimpleSegment) Sentences(transcriptData []model.TranscriptionData, endTime *int) []SimpleSegment {
	var segments []SimpleSegment
	for _, data := range transcriptData {
		if !data.IsFinal {
			return nil
		}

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
		*endTime += transcriptData[len(transcriptData)-1].Speech.Tokens[len(transcriptData[len(transcriptData)-1].Speech.Tokens)-1].End
	}
	return segments
}

func Words(nbWords int, transcriptData []model.TranscriptionData, endTime *int) []WordsSegment {
	segments := []WordsSegment{}
	segmentIndex := -1

	for dataIndex, data := range transcriptData {
		if !data.IsFinal {
			continue
		}
		words := ""
		for tokenIndex, token := range data.Speech.Tokens {
			if tokenIndex%nbWords == 0 {
				segments = append(segments, WordsSegment{
					StartTime: *endTime + token.Start,
					Words:     []SimpleSegment{},
				})
				words = ""
				segmentIndex++
			}

			segments[segmentIndex].Words = append(segments[segmentIndex].Words, SimpleSegment{StartTime: *endTime + token.Start, EndTime: *endTime + token.End, Text: token.Token})
			words += token.Token + " "

			if tokenIndex == (nbWords-1) || (dataIndex == len(transcriptData)-1 && tokenIndex == len(data.Speech.Tokens)-1) {
				segments[segmentIndex].EndTime = *endTime + token.End
				segments[segmentIndex].Text = strings.TrimSuffix(words, " ")
			}
		}
		*endTime += data.Speech.Tokens[len(data.Speech.Tokens)-1].End
	}

	return segments
}

func (f FeedSegment) ProcessSegment(data model.TranscriptionData, endTime *int) []Segment {
	log.Print("Processing FeedSegment")
	// Implement FeedSegment processing logic here
	return []Segment{}
}
