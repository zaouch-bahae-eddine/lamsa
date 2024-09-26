package main

import (
	"fmt"
	"image"
	"image/color"

	"gocv.io/x/gocv"
)

type SimpleSegment struct {
	StartTime int
	EndTime   int
	Text      string
}

func addSubtitlesToVideo(inputVideo, outputVideo string, segments []SimpleSegment) error {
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
				currentSubtitle = segment.Text
				break
			}
		}

		// Add subtitle to the frame
		if currentSubtitle != "" {
			frame.CopyTo(&overlay)

			// Create a semi-transparent black rectangle
			gocv.Rectangle(&overlay, image.Rect(0, height-60, width, height), color.RGBA{0, 0, 0, 180}, -1)

			// Add the text
			gocv.PutText(&overlay, currentSubtitle, image.Pt(10, height-20), gocv.FontHersheySimplex, 0.7, color.RGBA{255, 255, 255, 255}, 2)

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

func main() {
	inputVideo := "input_video.mp4"
	outputVideo := "output_video_with_subtitles.mp4"

	segments := []SimpleSegment{
		{StartTime: 0, EndTime: 3000, Text: "Hello, this is the first subtitle."},
		{StartTime: 3000, EndTime: 6000, Text: "This is the second subtitle."},
		{StartTime: 6000, EndTime: 9000, Text: "And this is the third subtitle."},
	}

	if err := addSubtitlesToVideo(inputVideo, outputVideo, segments); err != nil {
		fmt.Printf("Error adding subtitles to video: %v\n", err)
		return
	}

	fmt.Println("Video processing completed successfully.")
}
