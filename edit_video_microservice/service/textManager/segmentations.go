package textManager

import (
	"edit_video_microservice/db/model"
	"log"

	"github.com/abdullahdiaa/garabic"
	"golang.org/x/image/font"
)

type Segment interface {
	// Sentences(data model.TranscriptionData, endTime *int) []SimpleSegment
	Lines(nbWords int, transcriptData []model.TranscriptionData, endTime *int, spaceW int, face font.Face, ArabicOrientation bool) []LineSegment
}

type Token struct {
	StartTime int
	EndTime   int
	Width     int
	Text      string
}

// Words in each line
type LineSegment struct {
	StartTime  int
	EndTime    int
	Text       string
	Lines      [][]Token
	LinesWidth []int
}

type FeedSegment struct{}

// TODO UPDATE RETURNED TYPE
// func (s SimpleSegment) Sentences(transcriptData []model.TranscriptionData, endTime *int) []SimpleSegment {
// 	var segments []SimpleSegment
// 	for _, data := range transcriptData {
// 		if !data.IsFinal {
// 			return nil
// 		}

// 		sentences := strings.Split(data.Text, ".")
// 		sentencesLen := len(sentences)
// 		nextStartIndex := 0
// 		for _, sentence := range sentences {
// 			if sentence == "" {
// 				continue
// 			}

// 			words := strings.Split(sentence, " ")
// 			lastWord := words[len(words)-1]
// 			if sentencesLen > 1 || (sentencesLen == 1 && data.Text != sentence) {
// 				lastWord += "."
// 			}
// 			for index, token := range data.Speech.Tokens[nextStartIndex:] {
// 				if token.Token == lastWord {
// 					end := *endTime + token.End
// 					segments = append(segments, SimpleSegment{
// 						StartTime: *endTime + data.Speech.Tokens[nextStartIndex].Start,
// 						EndTime:   end,
// 						Text:      sentence,
// 					})
// 					nextStartIndex = index + 1
// 				}
// 			}
// 		}
// 		*endTime += transcriptData[len(transcriptData)-1].Speech.Tokens[len(transcriptData[len(transcriptData)-1].Speech.Tokens)-1].End
// 	}
// 	return segments
// }

/**
	* This function is used to split the text into lines
	* @param nbWords: number of words in each line
	* @param transcriptData: the transcription data
	* @param endTime: the end time of the last token
	* @param spaceW: the width of the frame where the text will be displayed
	* @param face: the font face
	* @param ArabicOrientation: the text orientation Exmple: "rtl" for arabic and "ltr" for english
**/
func Lines(nbWords int, transcriptData []model.TranscriptionData, endTime *int, spaceW int, face font.Face, ArabicOrientation bool) []LineSegment {
	lineSegement := []LineSegment{}
	segmentIndex := -1
	lineIndex := 0
	currentLineWidth := 0.0

	for _, data := range transcriptData {
		// TODO: in the transcription microservice, we shold save the final data only
		if !data.IsFinal {
			continue
		}

		for tokenIndex, token := range data.Speech.Tokens {
			if tokenIndex%nbWords == 0 {
				lineSegement = append(lineSegement, LineSegment{
					StartTime:  *endTime + token.Start,
					Lines:      [][]Token{},
					LinesWidth: []int{},
				})
				segmentIndex++
				lineIndex = 0
				currentLineWidth = 0.0
			}

			if MeasureTextWidth(face, token.Token)+currentLineWidth > float64(spaceW) {
				currentLineWidth = 0.0
				lineIndex++
			}

			// for arabic text
			if currentLineWidth == 0.0 {
				if ArabicOrientation {
					lineSegement[segmentIndex].Text = garabic.Shape(token.Token)
				} else {
					lineSegement[segmentIndex].Text = token.Token
				}
			} else {
				if ArabicOrientation {
					lineSegement[segmentIndex].Text = garabic.Shape(token.Token) + " " + lineSegement[lineIndex].Text
				} else {
					lineSegement[segmentIndex].Text += " " + token.Token
				}
			}

			lineSegement[segmentIndex].Lines[lineIndex] = append(lineSegement[segmentIndex].Lines[lineIndex], Token{StartTime: *endTime + token.Start, EndTime: *endTime + token.End, Width: int(MeasureTextWidth(face, token.Token)), Text: token.Token})
			lineSegement[segmentIndex].EndTime = *endTime + token.End
			currentLineWidth += MeasureTextWidth(face, token.Token)
			lineSegement[segmentIndex].LinesWidth[lineIndex] = int(currentLineWidth)
		}
		*endTime += data.Speech.Tokens[len(data.Speech.Tokens)-1].End
	}

	return lineSegement
}

func (f FeedSegment) ProcessSegment(data model.TranscriptionData, endTime *int) []Segment {
	log.Print("Processing FeedSegment")
	// Implement FeedSegment processing logic here
	return []Segment{}
}
