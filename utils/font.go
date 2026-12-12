package utils

import (
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func FitText(face font.Face, text string, width int) string {
	limit := fixed.I(width)
	if font.MeasureString(face, text) <= limit {
		return text
	}

	remaining := limit - font.MeasureString(face, "...")
	var previous rune
	for i, r := range text {
		advance, _ := face.GlyphAdvance(r)
		if i > 0 {
			advance += face.Kern(previous, r)
		}
		if advance > remaining {
			return text[:i] + "..."
		}

		remaining -= advance
		previous = r
	}

	return text
}
