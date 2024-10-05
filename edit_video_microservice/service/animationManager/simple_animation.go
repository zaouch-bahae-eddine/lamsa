package animationManager

import (
	"edit_video_microservice/service/editingManager"
	"edit_video_microservice/service/textManager"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"

	"gocv.io/x/gocv"
	"golang.org/x/image/font"
)

type AnimationManagerInterface interface {
	AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment, face font.Face) error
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

func (opt *animationManager) AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment, face font.Face) error {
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
		for i, segment := range segments {
			if float64(segment.StartTime) <= currentTime && currentTime < float64(segment.EndTime) {
				currentSubtitle = segment.Text
				currentSegmentIndex = i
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
					log.Printf("Token %d s: %d; e:%d\n", int(currentTime), token.StartTime, token.EndTime)
					wordPosX += token.Width
					if token.StartTime < int(currentTime) && token.EndTime > int(currentTime) {
						d.Dot = editingManager.TextPos(opt.Font.Orientation, opt.Frame.TopLeft.Y, opt.Frame.TopLeft.X, opt.Frame.BottomRight.X, i, int(lineHeight), wordPosX, int(spacebetweenLines))
						d.Src = image.NewUniform(color.RGBA{255, 255, 255, 255})
						d.DrawString(token.Text)
						break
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
