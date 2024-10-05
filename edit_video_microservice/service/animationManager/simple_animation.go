package animationManager

import (
	"edit_video_microservice/service/editingManager"
	"edit_video_microservice/service/textManager"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"

	"gocv.io/x/gocv"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type AnimationManagerInterface interface {
	AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment) error
}

type Rectangle struct {
	TopLeft     image.Point
	BottomRight image.Point
	Color       color.RGBA
}
type FontOptions struct {
	Size        float64
	Color       color.RGBA
	Family      string
	Orientation string // Possible values: "ltr", "rtl", "center"
	LineSpacing float64
}

type animationManager struct {
	Frame Rectangle
	Font  FontOptions
}

func NewAninmationManager(frame Rectangle, fontOption FontOptions) AnimationManagerInterface {
	return &animationManager{
		Frame: frame,
		Font:  fontOption,
	}
}
func (opt *animationManager) AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment) error {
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
	log.Printf("FPS: %f, Width: %d, Height: %d\n", fps, width, height)

	// Create VideoWriter object
	writer, err := gocv.VideoWriterFile(outputVideo, "mp4v", fps, width, height, true)
	if err != nil {
		return fmt.Errorf("error creating video writer: %v", err)
	}
	defer writer.Close()

	// Load the font
	fontData, err := os.ReadFile(fmt.Sprintf("./fonts/%s", opt.Font.Family))
	if err != nil {
		return fmt.Errorf("error reading font file: %v", err)
	}

	ttf, err := opentype.Parse(fontData)
	if err != nil {
		return fmt.Errorf("error parsing font: %v", err)
	}

	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{
		Size: opt.Font.Size,
		DPI:  72,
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
	lineHeight := textManager.GetLineHeight(face)
	spacebetweenLines := textManager.GetLineSpacing(face) + (opt.Font.LineSpacing * 10)

	for {
		if ok := video.Read(&frame); !ok {
			break
		}
		currentTime := float64(frameCount) / fps * 1000

		// Find the current segment
		var currentSubtitle string
		for _, segment := range segments[currentSegmentIndex:] {
			if float64(segment.StartTime) <= currentTime && currentTime < float64(segment.EndTime) {
				currentSegmentIndex++
				break
			}
		}

		// Add subtitle to the frame
		if currentSubtitle != "" {
			frame.CopyTo(&overlay)

			// Create frame rectangle
			gocv.Rectangle(&overlay, image.Rect(
				opt.Frame.TopLeft.X,
				opt.Frame.TopLeft.Y,
				opt.Frame.BottomRight.X,
				opt.Frame.BottomRight.Y+int((lineHeight+spacebetweenLines)*float64(len(segments[currentSegmentIndex].Lines))),
			), opt.Frame.Color, -1)

			gocv.Rectangle(&overlay, image.Rect(
				0,
				0,
				5,
				360,
			), color.RGBA{0, 0, 255, 255}, -1)
			gocv.Rectangle(&overlay, image.Rect(
				0,
				0,
				7,
				50,
			), color.RGBA{255, 255, 255, 255}, -1)

			// Convert gocv.Mat to image.Image
			img, _ := overlay.ToImage()
			rgba := image.NewRGBA(img.Bounds())
			draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)

			d := &font.Drawer{
				Dst:  rgba,
				Src:  image.NewUniform(opt.Font.Color),
				Face: face,
			}

			for i, line := range segments[currentSegmentIndex].Lines {
				d.Dot = editingManager.TextPos(opt.Font.Orientation, opt.Frame.TopLeft.Y, opt.Frame.TopLeft.X, opt.Frame.BottomRight.X, i, int(lineHeight), segments[currentSegmentIndex].LinesWidth[i], int(spacebetweenLines))

				d.DrawString(segments[currentSegmentIndex].Text)
				wordPosX := segments[currentSegmentIndex].LinesWidth[i]

				for _, token := range line {
					if token.StartTime > int(currentTime) && token.EndTime < int(currentTime) {
						d.Dot = editingManager.TextPos(opt.Font.Orientation, opt.Frame.TopLeft.Y, opt.Frame.TopLeft.X, opt.Frame.BottomRight.X, i, int(lineHeight), wordPosX, int(spacebetweenLines))
						d.Src = image.NewUniform(color.RGBA{255, 255, 255, 255})
						d.DrawString(token.Text)
						wordPosX += token.Width
					}
				}
				overlay, _ = gocv.ImageToMatRGB(rgba)

				// Blend the overlay with the original frame
				gocv.AddWeighted(overlay, 1, frame, 0, 0.0, &frame)
			}
		}

		// Write the frame
		if err := writer.Write(frame); err != nil {
			return fmt.Errorf("error writing frame: %v", err)
		}

		frameCount++
		if frameCount == 500 {
			break
		}
	}
	return nil
}
