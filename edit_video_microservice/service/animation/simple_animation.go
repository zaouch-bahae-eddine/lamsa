package animation

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"strings"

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
		Hinting: font.HintingNone,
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
				currentSubtitle = garabic.Shape(segment.Text)
				currentSegmentIndex = segmentIndex
				break
			}
		}

		// Add subtitle to the frame
		if currentSubtitle != "" {
			// Wrap the text
			wrapedSubtitles := wrapText(currentSubtitle, face, width-textOptions.Frame.TopLeft.X-textOptions.Frame.BottomRight.X-20)

			frame.CopyTo(&overlay)

			// Create frame rectangle
			gocv.Rectangle(&overlay, image.Rect(
				textOptions.Frame.TopLeft.X,
				height-textOptions.Frame.TopLeft.Y*len(wrapedSubtitles),
				width-textOptions.Frame.BottomRight.X,
				height-textOptions.Frame.BottomRight.Y,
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

			spacebetweenLines := 6
			for i, line := range wrapedSubtitles {
				recWidth := width - textOptions.Frame.BottomRight.X - textOptions.Frame.TopLeft.X
				recHeight := textOptions.Frame.TopLeft.Y - textOptions.Frame.BottomRight.Y
				log.Printf("recWidth: %d, recHeight: %d", recWidth, recHeight)
				log.Printf("lineWidth: %d, lineHeight: %d", int(line.Width), int(GetLineHeight(face)))
				d.Dot.X = fixed.Int26_6((textOptions.Frame.TopLeft.X + recWidth - int(line.Width) - 10) * -64)
				d.Dot.Y = fixed.Int26_6((-height + textOptions.Frame.TopLeft.Y + 10 + ((int(GetLineHeight(face)) + spacebetweenLines) * i)) * -64)
				log.Print(d.Dot.X, d.Dot.Y, line.Text)
				d.DrawString(line.Text)
			}
			// log.Printf("Height: %d, Width: %d", height, width)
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
	if len(words) == 0 {
		return nil
	}

	lines := []sentence{}
	currentLine := words[0]

	for _, word := range words[1:] {
		width := measureTextWidth(face, currentLine+" "+word)
		if width <= float64(maxWidth) {
			currentLine += " " + word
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
