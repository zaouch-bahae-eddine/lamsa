package editingManager

import (
	"log"

	"golang.org/x/image/math/fixed"
)

func TextPos(orientation string, top int, left int, right int, lineIndex int, lineH int, lineW int, spaceInderLine int) fixed.Point26_6 {
	var x, y fixed.Int26_6
	switch orientation {
	case "rtl":
		x = fixed.I(right - lineW)
		log.Println("right: ", right, "lineW: ", lineW, "x: ", right-lineW)
	case "center":
		x = fixed.I(left + (right-left-lineW)/2)
	case "ltr":
		x = fixed.I(left * 64)
		log.Println("left", left)
	}
	y = fixed.I(top + lineH + (lineIndex * spaceInderLine))

	return fixed.Point26_6{X: x, Y: y}
}
