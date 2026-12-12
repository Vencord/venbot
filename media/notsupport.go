package media

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"venbotgo/assets"
)

type ChannelLabel struct {
	Category string
	Channel  string
	Caption  string
}

var notSupportTemplate = sync.OnceValues(func() (image.Image, error) {
	data, err := assets.Files.ReadFile("templates/notsupport.png")
	if err != nil {
		return nil, err
	}

	return decode(data)
})

var notSupportFont = sync.OnceValues(func() (*opentype.Font, error) {
	return opentype.Parse(gomedium.TTF)
})

func NotSupport(destination, origin ChannelLabel) ([]byte, error) {
	background, err := notSupportTemplate()
	if err != nil {
		return nil, err
	}

	typeface, err := notSupportFont()
	if err != nil {
		return nil, err
	}

	newFace := func(size float64) (font.Face, error) {
		return opentype.NewFace(typeface, &opentype.FaceOptions{
			Size: size,
			DPI:  72,
		})
	}

	category, err := newFace(12)
	if err != nil {
		return nil, err
	}
	defer category.Close()

	channel, err := newFace(16)
	if err != nil {
		return nil, err
	}
	defer channel.Close()

	caption, err := newFace(25)
	if err != nil {
		return nil, err
	}
	defer caption.Close()

	dst := image.NewRGBA(background.Bounds())
	draw.Draw(dst, dst.Bounds(), background, image.Point{}, draw.Src)

	drawLabel := func(text string, face font.Face, ink color.Color, x, y, width int) {
		d := font.Drawer{
			Dst:  dst,
			Src:  image.NewUniform(ink),
			Face: face,
			Dot:  fixed.P(x, y),
		}
		d.DrawString(fitLabel(face, text, width))
	}

	gray := color.RGBA{R: 0x94, G: 0x9b, B: 0xa4, A: 255}
	lime := color.RGBA{G: 255, A: 255}
	red := color.RGBA{R: 255, A: 255}

	drawLabel(strings.ToUpper(destination.Category), category, gray, 18, 83, 218)
	drawLabel(destination.Channel, channel, gray, 42, 112, 163)
	drawLabel(destination.Caption, caption, lime, 120, 20, 280)

	drawLabel(strings.ToUpper(origin.Category), category, gray, 18, 215, 218)
	drawLabel(origin.Channel, channel, gray, 42, 244, 163)
	drawLabel(origin.Caption, caption, red, 220, 180, 180)

	return encodePNG(dst)
}

func fitLabel(face font.Face, text string, width int) string {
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
