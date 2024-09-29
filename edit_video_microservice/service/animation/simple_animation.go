package animation

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"strings"
	"unicode"

	"edit_video_microservice/service/textSegmentation"

	"github.com/abdullahdiaa/garabic"
	"gocv.io/x/gocv"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Rectangle struct {
	TopLeft     image.Point
	BottomRight image.Point
	Color       color.RGBA
}
type FontOptions struct {
	Size   float64
	Color  color.RGBA
	Family string
}

type TextOptions struct {
	Frame Rectangle
	Font  FontOptions
}

func AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textSegmentation.SimpleSegment, textOptions TextOptions) error {
	// Open the video file
	video, err := gocv.VideoCaptureFile(inputVideo)
	if err != nil {
		return fmt.Errorf("error opening video: %v", err)
	}
	defer video.Close()

	// Get video properties
	fps := video.Get(gocv.VideoCaptureFPS)
	width := int(video.Get(gocv.VideoCaptureFrameWidth))
	height := int(video.Get(gocv.VideoCaptureFrameHeight))

	// Create VideoWriter object
	writer, err := gocv.VideoWriterFile(outputVideo, "mp4v", fps, width, height, true)
	if err != nil {
		return fmt.Errorf("error creating video writer: %v", err)
	}
	defer writer.Close()

	// Load the font
	fontData, err := os.ReadFile(fmt.Sprintf("./fonts/%s", textOptions.Font.Family))
	if err != nil {
		return fmt.Errorf("error reading font file: %v", err)
	}

	ttf, err := opentype.Parse(fontData)
	if err != nil {
		return fmt.Errorf("error parsing font: %v", err)
	}

	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{
		Size:    textOptions.Font.Size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return fmt.Errorf("error creating font face: %v", err)
	}

	frame := gocv.NewMat()
	defer frame.Close()

	overlay := gocv.NewMat()
	defer overlay.Close()

	frameCount := 0
	currentSegmentIndex := 0
	spacebetweenLines := 5
	paddingX := 5
	paddingY := 10
	for {
		if ok := video.Read(&frame); !ok {
			break
		}

		// Convert frame count to milliseconds
		currentTime := float64(frameCount) / fps * 1000

		// Find the current subtitle
		var currentSubtitle string
		for segmentIndex, segment := range segments[currentSegmentIndex:] {
			if float64(segment.StartTime) <= currentTime && currentTime < float64(segment.EndTime) {
				if isArabic(segment.Text) {
					currentSubtitle = garabic.Shape(segment.Text)
				} else {
					currentSubtitle = segment.Text
				}
				currentSegmentIndex = segmentIndex
				break
			}
		}

		// Add subtitle to the frame
		if currentSubtitle != "" {
			// Wrap the text
			wrapedSubtitles := wrapText(currentSubtitle, face, textOptions.Frame.BottomRight.X-textOptions.Frame.TopLeft.X-(2*paddingX))

			frame.CopyTo(&overlay)
			// Create frame rectangle
			gocv.Rectangle(&overlay, image.Rect(
				textOptions.Frame.TopLeft.X,
				textOptions.Frame.TopLeft.Y,
				textOptions.Frame.BottomRight.X,
				textOptions.Frame.BottomRight.Y+len(wrapedSubtitles)*int(GetLineHeight(face))+((len(wrapedSubtitles)-1)*spacebetweenLines),
			), textOptions.Frame.Color, -1)

			// Convert gocv.Mat to image.Image
			img, _ := overlay.ToImage()
			rgba := image.NewRGBA(img.Bounds())
			draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)

			// Add the text using the custom font
			d := &font.Drawer{
				Dst:  rgba,
				Src:  image.NewUniform(textOptions.Font.Color),
				Face: face,
			}

			for i, line := range wrapedSubtitles {
				recWidth := textOptions.Frame.BottomRight.X - textOptions.Frame.TopLeft.X

				d.Dot.X = fixed.Int26_6((textOptions.Frame.TopLeft.X + recWidth - int(line.Width) - paddingX) * 64)

				posY := textOptions.Frame.TopLeft.Y + ((i) * int(GetLineHeight(face))) + (i * spacebetweenLines)
				if i == 0 {
					posY += paddingY
				}
				d.Dot.Y = fixed.Int26_6(posY * 64)
				// log.Print(d.Dot.X, d.Dot.Y, line.Text)

				d.DrawString(line.Text)
			}

			// Convert back to gocv.Mat
			overlay, _ = gocv.ImageToMatRGB(rgba)

			// Blend the overlay with the original frame
			gocv.AddWeighted(overlay, 1, frame, 0, 0.0, &frame)
		}

		// Write the frame
		if err := writer.Write(frame); err != nil {
			return fmt.Errorf("error writing frame: %v", err)
		}

		frameCount++
	}

	return nil
}

type sentence struct {
	Text  string
	Width float64
}

func wrapText(text string, face font.Face, maxWidth int) []sentence {
	words := strings.Fields(text)
	if isArabic(words[0]) {
		words = reverseWords(words)
		log.Print("revers wods", words)
	}

	// log.Print("words", words)
	// Reverse the words if the text is Arabic
	//words = reverseWords(words)
	// log.Print("revers wods", words)

	if len(words) == 0 {
		return nil
	}
	lines := []sentence{}
	currentLine := words[0]
	log.Print("currentLine", currentLine)
	for _, word := range words[1:] {
		width := measureTextWidth(face, currentLine+" "+word)
		if width <= float64(maxWidth) {
			if isArabic(word) {
				currentLine = word + " " + currentLine
			} else {
				currentLine += " " + word
			}
		} else {
			lines = append(lines, sentence{
				Text:  currentLine,
				Width: measureTextWidth(face, currentLine),
			})
			currentLine = word
		}
	}

	lines = append(lines, sentence{
		Text:  currentLine,
		Width: measureTextWidth(face, currentLine),
	})
	return lines
}

func measureTextWidth(face font.Face, text string) float64 {
	width := font.MeasureString(face, text)

	// Convert fixed.Int26_6 to float64 (pixels)
	pixelWidth := float64(width) / 64

	return pixelWidth
}

func GetLineHeight(face font.Face) float64 {
	metrics := face.Metrics()
	return FixedToPixels(metrics.Height)
}

// FixedToPixels converts fixed.Int26_6 to pixels
func FixedToPixels(fixedPoint fixed.Int26_6) float64 {
	return float64(fixedPoint) / 64
}

// reverseWords reverses the order of words in a slice of strings.
func reverseWords(words []string) []string {
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return words
}

func isArabic(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Arabic) {
			return true
		}
	}
	return false
}
