package textManager

import (
	"unicode"

	"golang.org/x/image/font"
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
