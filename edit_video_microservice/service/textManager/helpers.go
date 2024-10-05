package textManager

import (
	"fmt"
	"os"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// FixedToPixels converts fixed.Int26_6 to pixels
func FixedToPixels(fixedPoint fixed.Int26_6) float64 {
	return float64(fixedPoint) / 64
}

func MeasureTextWidth(face font.Face, text string) float64 {
	width := font.MeasureString(face, text)

	// Convert fixed.Int26_6 to float64 (pixels)
	pixelWidth := float64(width) / 64

	return pixelWidth
}

func GetLineHeight(face font.Face) float64 {
	metrics := face.Metrics()
	return FixedToPixels(metrics.Ascent + metrics.Descent)
}

func GetLineSpacing(face font.Face) float64 {
	metrics := face.Metrics()
	return FixedToPixels(metrics.Height)
}

func IsArabic(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Arabic) {
			return true
		}
	}
	return false
}

// reverseWords reverses the order of words in a slice of strings.
func reverseWords(words []string) []string {
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return words
}

// Load the font
func LoadFont(fontFile string, fontSize float64) (font.Face, error) {
	fontData, err := os.ReadFile(fmt.Sprintf("./fonts/%s", fontFile))
	if err != nil {
		return nil, fmt.Errorf("error reading font file: %v", err)
	}

	ttf, err := opentype.Parse(fontData)
	if err != nil {
		return nil, fmt.Errorf("error parsing font: %v", err)
	}

	face, err := opentype.NewFace(ttf, &opentype.FaceOptions{
		Size: fontSize,
		DPI:  72,
	})
	if err != nil {
		return nil, fmt.Errorf("error creating font face: %v", err)
	}

	return face, nil
}
