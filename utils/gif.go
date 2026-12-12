package utils

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"

	"github.com/soniakeys/quant/median"
	"golang.org/x/image/draw"
)

type Animation struct {
	gif.GIF
	Canvas  *image.RGBA
	palette color.Palette
	indices [32768]byte
}

func NewAnimation(width, height int, avatar *Avatar, frames []image.Image) *Animation {
	sample := image.NewRGBA(image.Rect(0, 0, 256, 256))
	src := avatar.Current()
	draw.ApproxBiLinear.Scale(sample, sample.Bounds(), src, src.Bounds(), draw.Src, nil)

	if animation := avatar.animation; animation != nil {
		for i := range 8 {
			patch := animation.Image[i*len(animation.Image)/8]
			x := i * 32
			draw.ApproxBiLinear.Scale(sample, image.Rect(x, 192, x+32, 224), patch, patch.Bounds(), draw.Over, nil)
		}
	}

	if len(frames) > 0 {
		for i := range 4 {
			frame := frames[i*len(frames)/4]
			y := i * 48
			draw.ApproxBiLinear.Scale(sample, image.Rect(0, y, 256, y+48), frame, frame.Bounds(), draw.Src, nil)
		}
	}

	palette := median.Quantizer(254).Palette(sample).ColorPalette()
	palette = append(color.Palette{color.Transparent, color.RGBA{R: 255, A: 255}}, palette...)

	out := &Animation{
		Canvas:  image.NewRGBA(image.Rect(0, 0, width, height)),
		palette: palette,
	}
	out.Config = image.Config{Width: width, Height: height, ColorModel: palette}

	return out
}

func (a *Animation) AddFrame(bounds image.Rectangle, delay int) {
	frame := image.NewPaletted(bounds, a.palette)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		offset := a.Canvas.PixOffset(bounds.Min.X, y)
		row := a.Canvas.Pix[offset : offset+4*bounds.Dx()]
		target := frame.Pix[frame.PixOffset(bounds.Min.X, y):]

		for x := range bounds.Dx() {
			p := row[x*4:]
			if p[3] < 128 {
				continue
			}

			key := int(p[0]>>3)<<10 | int(p[1]>>3)<<5 | int(p[2]>>3)
			index := a.indices[key]
			if index == 0 {
				index = byte(1 + a.palette[1:].Index(color.RGBA{p[0], p[1], p[2], 255}))
				a.indices[key] = index
			}

			target[x] = index
		}
	}

	a.Image = append(a.Image, frame)
	a.Delay = append(a.Delay, delay)
	a.Disposal = append(a.Disposal, gif.DisposalBackground)
}

func (a *Animation) Encode() ([]byte, error) {
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &a.GIF); err != nil {
		return nil, err
	}
	if buf.Len() > 10<<20 {
		return nil, errors.New("GIF too large")
	}

	return buf.Bytes(), nil
}
