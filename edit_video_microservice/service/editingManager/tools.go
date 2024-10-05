package editingManager

import (
	"golang.org/x/image/math/fixed"
)

func TextPos(orientation string, top int, left int, right int, lineIndex int, lineH int, lineW int, spaceInderLine int) fixed.Point26_6 {
	var x, y fixed.Int26_6
	switch orientation {
	case "rtl":
		x = fixed.Int26_6((right - lineW) * 64)
	case "center":
		x = fixed.Int26_6((left + (right-left-lineW)/2) * 64)
	case "ltr":
		x = fixed.Int26_6(left * 64)
	}
	y = fixed.Int26_6((top + lineH + (lineIndex * spaceInderLine)) * 64)

	return fixed.Point26_6{X: x, Y: y}
}
