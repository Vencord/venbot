package utils

import (
	"math"
	"unicode/utf16"
)

// Alea's first sample depends only on the first of its three seed values.
func SeededRandom(seed string) float64 {
	const scale = 1 << 32
	n := float64(0xefc8249d)

	mash := func(data string) float64 {
		for _, unit := range utf16.Encode([]rune(data)) {
			n += float64(unit)
			h := 0.02519603282416938 * n
			n = math.Trunc(h)
			h = (h - n) * n
			n = math.Trunc(h)
			n += (h - n) * scale
		}

		return float64(uint32(uint64(n))) / scale
	}

	s := mash(" ")
	mash(" ")
	mash(" ")

	s -= mash(seed)
	if s < 0 {
		s++
	}

	t := 2091639*s + 1.0/scale
	return t - math.Trunc(t)
}
