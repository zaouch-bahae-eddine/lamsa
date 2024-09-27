package animation

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"

	"edit_video_microservice/service/textSegmentation"

	"github.com/abdullahdiaa/garabic"
	"gocv.io/x/gocv"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func AddSubtitlesToVideo(inputVideo, outputVideo string, segments []textSegmentation.SimpleSegment, fontPath string) error {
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
	fontData, err := os.ReadFile(fontPath)
	if err != nil {
		return fmt.Errorf("error reading font file: %v", err)
	}

	f, err := opentype.Parse(fontData)
	if err != nil {
		return fmt.Errorf("error parsing font: %v", err)
	}

	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    24,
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

	for {
		if ok := video.Read(&frame); !ok {
			break
		}

		// Convert frame count to milliseconds
		currentTime := float64(frameCount) / fps * 1000

		// Find the current subtitle
		var currentSubtitle string
		for _, segment := range segments {
			if float64(segment.StartTime) <= currentTime && currentTime < float64(segment.EndTime) {
				currentSubtitle = garabic.Shape(garabic.Normalize(segment.Text))
				break
			}
		}

		// Add subtitle to the frame
		if currentSubtitle != "" {
			frame.CopyTo(&overlay)

			// Create a semi-transparent black rectangle
			gocv.Rectangle(&overlay, image.Rect(0, height-60, width, height), color.RGBA{0, 0, 0, 180}, -1)

			// Convert gocv.Mat to image.Image
			img, _ := overlay.ToImage()
			rgba := image.NewRGBA(img.Bounds())
			draw.Draw(rgba, rgba.Bounds(), img, image.Point{}, draw.Src)

			// Add the text using the custom font
			d := &font.Drawer{
				Dst:  rgba,
				Src:  image.NewUniform(color.RGBA{255, 255, 255, 255}),
				Face: face,
				Dot:  fixed.Point26_6{X: fixed.Int26_6(10 * 64), Y: fixed.Int26_6((height - 20) * 64)},
			}
			d.DrawString(currentSubtitle)

			// Convert back to gocv.Mat
			overlay, _ = gocv.ImageToMatRGB(rgba)

			// Blend the overlay with the original frame
			gocv.AddWeighted(overlay, 0.6, frame, 0.4, 0.0, &frame)
		}

		// Write the frame
		if err := writer.Write(frame); err != nil {
			return fmt.Errorf("error writing frame: %v", err)
		}

		frameCount++
	}

	return nil
}
