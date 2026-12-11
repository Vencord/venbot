package media

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/gif"
)

type avatar struct {
	still     image.Image
	animation *gif.GIF
	canvas    *image.RGBA
	snapshot  *image.RGBA
	index     int
	remaining int
}

func readAvatar(data []byte) (*avatar, error) {
	cfg, format, err := dimensions(data, 512*512)
	if err != nil {
		return nil, err
	}

	if format != "gif" {
		img, _, err := image.Decode(bytes.NewReader(data))
		return &avatar{still: img}, err
	}

	if !boundedGIF(data, min(300, 24_000_000/(cfg.Width*cfg.Height))) {
		return nil, errors.New("invalid or oversized animation")
	}

	animation, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	a := &avatar{
		animation: animation,
		canvas:    image.NewRGBA(image.Rect(0, 0, cfg.Width, cfg.Height)),
	}
	a.paint()

	return a, nil
}

// Count image blocks before DecodeAll allocates the decompressed frames.
func boundedGIF(data []byte, limit int) bool {
	if len(data) < 13 {
		return false
	}

	tableSize := func(flags byte) int {
		if flags&0x80 == 0 {
			return 0
		}

		return 3 << (1 + (flags & 7))
	}

	offset := 13 + tableSize(data[10])
	for offset < len(data) {
		switch data[offset] {
		case 0x3b:
			return true
		case 0x21:
			offset += 2
		case 0x2c:
			limit--
			if limit < 0 || offset+10 > len(data) {
				return false
			}
			offset += 11 + tableSize(data[offset+9])
		default:
			return false
		}

		for offset < len(data) {
			size := int(data[offset])
			offset += 1 + size
			if size == 0 {
				break
			}
		}
	}

	return false
}

func (a *avatar) paint() {
	frame := a.animation.Image[a.index]

	if a.animation.Disposal[a.index] == gif.DisposalPrevious {
		if a.snapshot == nil {
			a.snapshot = image.NewRGBA(a.canvas.Bounds())
		}
		copy(a.snapshot.Pix, a.canvas.Pix)
	}

	draw.Draw(a.canvas, frame.Bounds(), frame, frame.Rect.Min, draw.Over)
	a.remaining = max(1, a.animation.Delay[a.index])
}

func (a *avatar) current() image.Image {
	if a.animation == nil {
		return a.still
	}

	return a.canvas
}

func (a *avatar) advance(delay int) {
	if a.animation == nil {
		return
	}

	for delay >= a.remaining {
		delay -= a.remaining

		switch a.animation.Disposal[a.index] {
		case gif.DisposalBackground:
			bounds := a.animation.Image[a.index].Bounds()
			draw.Draw(a.canvas, bounds, image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(a.canvas.Pix, a.snapshot.Pix)
		}

		a.index = (a.index + 1) % len(a.animation.Image)
		a.paint()
	}

	a.remaining -= delay
}
