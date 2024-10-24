package textManager

import (
	"edit_video_microservice/db/model"
	"strings"

	"github.com/abdullahdiaa/garabic"
	"golang.org/x/image/font"
)

type SegmentInterface interface {
	Sementation(spaceW int, face font.Face, ArabicOrientation bool) []LineSegment
	Words(nbWords int, spaceW int, face font.Face, ArabicOrientation bool) []LineSegment
}

type Segment struct {
	endTime       int
	transcription []model.Transcription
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
	Lines      [][]Token
	LinesWidth []int
}

func NewSegment(transcription []model.Transcription) SegmentInterface {
	return &Segment{
		endTime:       0,
		transcription: transcription,
	}
}

/**
	* This function is used to split the text into lines
	* @transcriptions: the transcription data
	* @spaceW: the width of the frame where the text will be displayed
	* @face: the font face
	* @ArabicOrientation: the text orientation Exmple: "rtl" for arabic and "ltr" for english
**/
func (s *Segment) Sementation(spaceW int, face font.Face, ArabicOrientation bool) []LineSegment {
	var segments []LineSegment
	segmentIndex := -1
	for _, transcription := range s.transcription {
		for _, data := range transcription.Transcript {
			sentences := strings.Split(data.Text, ".")
			sentencesLen := len(sentences)
			nextStartIndex := 0
			for _, sentence := range sentences {
				if sentence == "" {
					continue
				}

				// for each (sementic) sentence, we create a new segment
				segments = append(segments, LineSegment{
					StartTime:  s.endTime + data.Speech.Tokens[nextStartIndex].Start,
					Lines:      make([][]Token, 1),
					LinesWidth: make([]int, 1),
				})
				currentLineWidth := 0
				lineIndex := 0
				segmentIndex++

				// adapt the last word of the sentence
				words := strings.Split(sentence, " ")
				lastWord := words[len(words)-1]
				if sentencesLen > 1 || (sentencesLen == 1 && data.Text != sentence) {
					lastWord += "."
				}

				// store the tokens of the sentence in the segment
				for _, token := range data.Speech.Tokens[nextStartIndex:] {
					shapedToken := token.Token
					if ArabicOrientation {
						shapedToken = garabic.Shape(shapedToken)
					}

					tokenWith := MeasureTextWidth(face, shapedToken)
					if currentLineWidth+tokenWith > spaceW {
						lineIndex++
						segments[segmentIndex].Lines = append(segments[segmentIndex].Lines, []Token{})
						segments[segmentIndex].LinesWidth = append(segments[segmentIndex].LinesWidth, 0)
						currentLineWidth = 0
					}

					segments[segmentIndex].Lines[lineIndex] = append(segments[segmentIndex].Lines[lineIndex], Token{
						StartTime: s.endTime + token.Start,
						EndTime:   s.endTime + token.End,
						Width:     tokenWith,
						Text:      shapedToken,
					})
					currentLineWidth += tokenWith
					segments[segmentIndex].LinesWidth[lineIndex] = currentLineWidth
					nextStartIndex++
					if token.Token == lastWord {
						segments[segmentIndex].EndTime = s.endTime + token.End
						break
					}
				}
			}
		}
		s.endTime += transcription.Transcript[len(transcription.Transcript)-1].Speech.Tokens[len(transcription.Transcript[len(transcription.Transcript)-1].Speech.Tokens)-1].End
	}
	return segments
}

/**
	* This function is used to split the text into lines
	* @param nbWords: number of words in each line
	* @param transcriptData: the transcription data
	* @param endTime: the end time of the last token
	* @param spaceW: the width of the frame where the text will be displayed
	* @param face: the font face
	* @param ArabicOrientation: the text orientation Exmple: "rtl" for arabic and "ltr" for english
**/
func (s *Segment) Words(nbWords int, spaceW int, face font.Face, ArabicOrientation bool) []LineSegment {
	lineSegments := []LineSegment{}
	segmentIndex := -1
	lineIndex := 0
	currentLineWidth := 0
	tokenIndex := -1
	for _, transcriptData := range s.transcription {
		for _, data := range transcriptData.Transcript {
			for _, token := range data.Speech.Tokens {
				tokenIndex++
				shapedToken := token.Token
				if ArabicOrientation {
					shapedToken = garabic.Shape(token.Token)
				}
				tokenWidth := MeasureTextWidth(face, shapedToken)

				if tokenIndex%nbWords == 0 {
					lineSegments = append(lineSegments, LineSegment{
						StartTime:  s.endTime + token.Start,
						Lines:      make([][]Token, 1),
						LinesWidth: make([]int, 1),
					})
					segmentIndex++
					lineIndex = 0
					currentLineWidth = 0.0
				}

				if tokenWidth+currentLineWidth > spaceW {
					currentLineWidth = 0
					lineIndex++
					// Ensure we have enough slices
					if lineIndex >= len(lineSegments[segmentIndex].Lines) {
						lineSegments[segmentIndex].Lines = append(lineSegments[segmentIndex].Lines, []Token{})
						lineSegments[segmentIndex].LinesWidth = append(lineSegments[segmentIndex].LinesWidth, 0)
					}
				}

				lineSegments[segmentIndex].Lines[lineIndex] = append(lineSegments[segmentIndex].Lines[lineIndex], Token{
					StartTime: s.endTime + token.Start,
					EndTime:   s.endTime + token.End,
					Width:     tokenWidth,
					Text:      shapedToken,
				})

				lineSegments[segmentIndex].EndTime = s.endTime + token.End
				currentLineWidth += tokenWidth
				lineSegments[segmentIndex].LinesWidth[lineIndex] = currentLineWidth
			}
		}
		s.endTime += transcriptData.Transcript[len(transcriptData.Transcript)-1].Speech.Tokens[len(transcriptData.Transcript[len(transcriptData.Transcript)-1].Speech.Tokens)-1].End
	}

	return lineSegments
}
