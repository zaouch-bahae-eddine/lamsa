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
func Lines(nbWords int, transcription []model.Transcription, endTime *int, spaceW int, face font.Face, ArabicOrientation bool) []LineSegment {
	lineSegments := []LineSegment{}
	segmentIndex := -1
	lineIndex := 0
	currentLineWidth := 0.0
	tokenIndex := -1
	for _, transcriptData := range transcription {
		for _, data := range transcriptData.Transcript {
			// TODO: in the transcription microservice, we shold save the final data only
			if !data.IsFinal {
				continue
			}

			for _, token := range data.Speech.Tokens {
				tokenIndex++
				tokenWidth := MeasureTextWidth(face, token.Token)
				if tokenIndex%nbWords == 0 {
					lineSegments = append(lineSegments, LineSegment{
						StartTime:  *endTime + token.Start,
						Lines:      make([][]Token, 1),
						LinesWidth: make([]int, 1),
						Text:       "",
					})
					segmentIndex++
					lineIndex = 0
					currentLineWidth = 0.0

					if len(lineSegments) > 1 {
						log.Print("Lies: ", lineSegments[segmentIndex-1].Lines)
					}
				}

				if tokenWidth+currentLineWidth > float64(spaceW) {
					currentLineWidth = 0.0
					lineIndex++
					// Ensure we have enough slices
					if lineIndex >= len(lineSegments[segmentIndex].Lines) {
						lineSegments[segmentIndex].Lines = append(lineSegments[segmentIndex].Lines, []Token{})
						lineSegments[segmentIndex].LinesWidth = append(lineSegments[segmentIndex].LinesWidth, 0)
					}
				}

				// for arabic text
				if lineSegments[segmentIndex].Text == "" {
					if ArabicOrientation {
						lineSegments[segmentIndex].Text = garabic.Shape(token.Token)
					} else {
						lineSegments[segmentIndex].Text = token.Token
					}
				} else {
					if ArabicOrientation {
						lineSegments[segmentIndex].Text = garabic.Shape(token.Token) + " " + lineSegments[segmentIndex].Text
					} else {
						lineSegments[segmentIndex].Text += " " + token.Token
					}
				}

				lineSegments[segmentIndex].Lines[lineIndex] = append(lineSegments[segmentIndex].Lines[lineIndex], Token{
					StartTime: *endTime + token.Start,
					EndTime:   *endTime + token.End,
					Width:     int(tokenWidth),
					Text: func() string {
						if ArabicOrientation {
							return garabic.Shape(token.Token)
						}
						return token.Token
					}(),
				})
				lineSegments[segmentIndex].EndTime = *endTime + token.End
				currentLineWidth += MeasureTextWidth(face, token.Token)
				lineSegments[segmentIndex].LinesWidth[lineIndex] = int(currentLineWidth)
			}
			*endTime += data.Speech.Tokens[len(data.Speech.Tokens)-1].End
		}
	}

	return lineSegments
}
