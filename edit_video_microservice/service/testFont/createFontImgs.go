package testFont

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/abdullahdiaa/garabic"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	fontSize    = 24
	imageWidth  = 800
	imageHeight = 600
)

var (
	sampleText = []string{
		"ا ب ت ث ج ح خ د ذ ر ز س ش ص ض ط ظ ع غ ف ق ك ل م ن ه و ي",
		"ما عارفينش علاش حيت داكشي ما كيبانش لينا بالعين المجردة. ما كيبانش لينا بحال كيفما كيبان لينا شي حد سمين بزاف. ما قادرش يتحرك. ما قادرش يتبع الطوبيس لا هرب عليه.",
		"ولا هو يهرب الى جرا من موراه شي كائن فضائي.",
	}
)

func CreateImgForFont() {

	outputDir := "./tmp/img"
	fontDir := "./fonts/AR/ttf"

	fontFiles, err := os.ReadDir(fontDir)
	if err != nil {
		log.Fatalf("Failed to read font directory: %v", err)
	}

	for _, file := range fontFiles {
		if !strings.HasSuffix(strings.ToLower(file.Name()), ".ttf") {
			continue
		}

		fontPath := filepath.Join(fontDir, file.Name())
		outputPath := filepath.Join(outputDir, strings.TrimSuffix(file.Name(), ".ttf")+".png")

		if err := processFont(fontPath, outputPath); err != nil {
			log.Printf("Error processing font %s: %v", file.Name(), err)
		} else {
			fmt.Printf("Processed font: %s\n", file.Name())
		}
	}
}

func processFont(fontPath, outputPath string) error {
	fontSize := 24
	// Read and parse the font
	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return fmt.Errorf("failed to read font file: %v", err)
	}

	parsedFont, err := opentype.Parse(fontBytes)
	if err != nil {
		return fmt.Errorf("failed to parse font: %v", err)
	}

	// Create the image
	img := image.NewRGBA(image.Rect(0, 0, imageWidth, imageHeight))

	// Fill the background
	for x := 0; x < imageWidth; x++ {
		for y := 0; y < imageHeight; y++ {
			img.Set(x, y, color.White)
		}
	}

	// Set up the font drawer
	face, _ := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size: float64(fontSize),
		DPI:  72,
	})

	drawer := font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.Black),
		Face: face,
	}

	// Draw the sample text
	for i, line := range sampleText {
		drawer.Dot = fixed.Point26_6{
			X: fixed.I(10),
			Y: fixed.I(50 + i*(fontSize*3/2)),
		}
		text := line
		if i > 0 {
			text = garabic.Shape(line)
		}
		drawer.DrawString(text)
	}

	// Save the image
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %v", err)
	}
	defer outputFile.Close()

	if err := png.Encode(outputFile, img); err != nil {
		return fmt.Errorf("failed to encode image: %v", err)
	}

	return nil
}
