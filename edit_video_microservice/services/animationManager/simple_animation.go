package animationManager

import (
	"edit_video_microservice/services/editingManager"
	"edit_video_microservice/services/textManager"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"gocv.io/x/gocv"
	"golang.org/x/image/font"
)

const TMP_OUTPUT_DIR = "tmp/output"

type AnimationManagerInterface interface {
	AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textManager.LineSegment, face font.Face) error
}

type Point struct {
	X, Y int
}

type Rectangle struct {
	TopLeft     Point
	BottomRight Point
	Color       color.RGBA
}
type FontOptions struct {
	Size        float64
	Color       color.RGBA
	Family      string
	Orientation string // Possible values: "ltr", "rtl", "center"
	LineSpacing float64
	WordSpacing float64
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
	// Create temporary file for video without audio
	tempDir := filepath.Dir(outputVideo)
	tempVideoPath := filepath.Join(tempDir, "temp_"+filepath.Base(outputVideo))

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
	log.Printf("Creating video writer: %s\n", outputVideo)
	writer, err := gocv.VideoWriterFile(tempVideoPath, "avc1", fps, width, height, true)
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
	spacebetweenLines := textManager.GetLineSpacing(face) + int(opt.Font.LineSpacing*10)
	curentStartTime := 0
	for {
		if ok := video.Read(&frame); !ok {
			break
		}
		currentTime := float64(frameCount) / fps * 1000

		// Find the current segment
		haveSubtitle := false
		for i, segment := range segments {
			if segment.StartTime < int(currentTime) && int(currentTime) < segment.EndTime {
				if curentStartTime != segment.StartTime {
					curentStartTime = segment.StartTime
				}
				haveSubtitle = true
				currentSegmentIndex = i
				break
			}
		}

		// Add subtitle to the frame
		if haveSubtitle {
			frame.CopyTo(&overlay)

			// Create frame rectangle
			gocv.Rectangle(&overlay, image.Rect(
				opt.Frame.TopLeft.X,
				opt.Frame.TopLeft.Y,
				opt.Frame.BottomRight.X,
				opt.Frame.BottomRight.Y+int((lineHeight+spacebetweenLines)*len(segments[currentSegmentIndex].Lines)),
			), opt.Frame.Color, -1)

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
				wordPosX := 0
				for _, token := range line {
					wordPosX += token.Width + int(opt.Font.WordSpacing*10)
					d.Dot = editingManager.TextPos(opt.Font.Orientation, opt.Frame.TopLeft.Y, opt.Frame.TopLeft.X, opt.Frame.BottomRight.X, i, lineHeight, wordPosX, spacebetweenLines)
					d.Src = image.NewUniform(opt.Font.Color)
					d.DrawString(token.Text)

					if token.StartTime < int(currentTime) && token.EndTime > int(currentTime) {
						d.Dot = editingManager.TextPos(opt.Font.Orientation, opt.Frame.TopLeft.Y, opt.Frame.TopLeft.X, opt.Frame.BottomRight.X, i, lineHeight, wordPosX, spacebetweenLines)
						d.Src = image.NewUniform(color.RGBA{255, 255, 255, 255})
						d.DrawString(token.Text)
					}
				}
			}
			overlay, _ = gocv.ImageToMatRGB(rgba)

			// Blend the overlay with the original frame
			gocv.AddWeighted(overlay, 1, frame, 0, 0.0, &frame)
		}

		// Write the frame
		if err := writer.Write(frame); err != nil {
			return fmt.Errorf("error writing frame: %v", err)
		}

		frameCount++
		// if frameCount == 1000 {
		// 	break
		// }
	}
	writer.Close()
	video.Close()

	// Add audio to the video
	// Combine video with original audio using FFmpeg
	cmd := exec.Command("ffmpeg",
		"-i", tempVideoPath, // Edited video
		"-i", inputVideo, // Original video (for audio)
		"-c:v", "copy", // Copy video without re-encoding
		"-c:a", "copy", // Copy audio without re-encoding
		"-map", "0:v:0", // Use video from first input
		"-map", "1:a:0", // Use audio from second input
		"-y", // Overwrite output file if exists
		outputVideo,
	)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error combining video and audio: %v", err)
	}

	// Clean up temp file
	os.Remove(tempVideoPath)
	return nil
}
