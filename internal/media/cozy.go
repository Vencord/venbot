package media

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

//go:embed bcc.svg
var cozySVG string

func Cozy(value string) ([]byte, error) {
	value = strings.ToLower(value)
	if value == "" {
		value = fmt.Sprintf("#%06x", rand.IntN(1<<24))
	} else {
		numeric := strings.Replace(value, "#", "0x", 1)
		if n, err := strconv.ParseUint(numeric, 0, 24); err == nil {
			value = fmt.Sprintf("#%06x", n)
		}
	}

	tint, err := oksvg.ParseSVGColor(value)
	if err != nil || tint == nil {
		return nil, errors.New("invalid color")
	}

	red, green, blue, _ := tint.RGBA()
	hex := fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8)
	svg := strings.ReplaceAll(cozySVG, "#1a2b3c", hex)

	icon, err := oksvg.ReadIconStream(strings.NewReader(svg))
	if err != nil {
		return nil, err
	}

	const size = 512
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	icon.SetTarget(0, 0, size, size)

	scanner := rasterx.NewScannerGV(size, size, dst, dst.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)

	return encodePNG(dst)
}
