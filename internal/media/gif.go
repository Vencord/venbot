package media

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math"
	"sync"

	"github.com/soniakeys/quant/median"
	"golang.org/x/image/draw"
)

//go:embed templates
var templates embed.FS

type template struct {
	Width, Height  int
	Delay          int
	Frames         int
	Filename       string
	AvatarLocation struct {
		X, Y, Width, Height int
	}
	images []image.Image
}

var hammer = sync.OnceValues(func() (*template, error) {
	return loadTemplate("hammer")
})

var talking = sync.OnceValues(func() (*template, error) {
	return loadTemplate("talking")
})

func loadTemplate(name string) (*template, error) {
	dir := "templates/" + name + "/"
	data, err := templates.ReadFile(dir + "config.json")
	if err != nil {
		return nil, err
	}

	var t template
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}

	for i := range t.Frames {
		file, err := templates.Open(fmt.Sprintf("%sframe-%d.png", dir, i))
		if err != nil {
			return nil, err
		}

		frame, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			return nil, err
		}

		t.images = append(t.images, frame)
	}

	return &t, nil
}

type animation struct {
	gif.GIF
	canvas  *image.RGBA
	palette color.Palette
	indices [32768]byte
}

func newAnimation(width, height int, avatar *avatar, frames []image.Image) *animation {
	sample := image.NewRGBA(image.Rect(0, 0, 256, 256))
	draw.ApproxBiLinear.Scale(sample, sample.Bounds(), avatar.current(), avatar.current().Bounds(), draw.Src, nil)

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

	out := &animation{
		canvas:  image.NewRGBA(image.Rect(0, 0, width, height)),
		palette: palette,
	}
	out.Config = image.Config{Width: width, Height: height, ColorModel: palette}

	return out
}

func (a *animation) add(bounds image.Rectangle, delay int) {
	frame := image.NewPaletted(bounds, a.palette)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		offset := a.canvas.PixOffset(bounds.Min.X, y)
		row := a.canvas.Pix[offset : offset+4*bounds.Dx()]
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

func (a *animation) encode() ([]byte, error) {
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, &a.GIF); err != nil {
		return nil, err
	}
	if buf.Len() > 10<<20 {
		return nil, errors.New("GIF too large")
	}

	return buf.Bytes(), nil
}

func GIF(ctx context.Context, data []byte, name, user string, reverse bool) (string, []byte, error) {
	avatar, err := readAvatar(data)
	if err != nil {
		return "", nil, err
	}

	var t *template
	switch name {
	case "hammer":
		t, err = hammer()
	case "talking":
		t, err = talking()
	case "jumpscare":
		result, err := jumpscare(ctx, avatar, reverse)
		return user + " jumpscare.gif", result, err
	default:
		return "", nil, errors.New("unknown template")
	}
	if err != nil {
		return "", nil, err
	}

	out := newAnimation(t.Width, t.Height, avatar, t.images)
	loc := t.AvatarLocation
	target := image.Rect(loc.X, loc.Y, loc.X+loc.Width, loc.Y+loc.Height)

	for i := range t.Frames {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}

		index := i
		if reverse {
			index = t.Frames - 1 - i
		}

		frame := t.images[index]
		draw.Draw(out.canvas, out.canvas.Bounds(), frame, frame.Bounds().Min, draw.Src)

		src := avatar.current()
		draw.ApproxBiLinear.Scale(out.canvas, target, src, src.Bounds(), draw.Over, nil)

		out.add(out.canvas.Bounds(), t.Delay/10)
		avatar.advance(t.Delay / 10)
	}

	result, err := out.encode()
	return fmt.Sprintf(t.Filename, user) + ".gif", result, err
}

func jumpscare(ctx context.Context, avatar *avatar, reverse bool) ([]byte, error) {
	const size = 400
	start, end, exponent := 10.0, 400.0, 1.015
	if reverse {
		start, end, exponent = end, start, 1/exponent
	}

	out := newAnimation(size, size, avatar, nil)
	for w := start; w >= min(start, end) && w <= max(start, end); w = math.Pow(w, exponent) {
		width := int(math.Round(w))
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		offset := (size - width) / 2
		target := image.Rect(offset, offset, offset+width, offset+width)

		src := avatar.current()
		draw.ApproxBiLinear.Scale(out.canvas, target, src, src.Bounds(), draw.Src, nil)

		out.add(target, 3)
		avatar.advance(3)
	}

	return out.encode()
}

func Anti(ctx context.Context, data []byte, width float64) ([]byte, error) {
	avatar, err := readAvatar(data)
	if err != nil {
		return nil, err
	}

	count := 1
	if avatar.animation != nil {
		count = len(avatar.animation.Image)
	}

	const size = 256
	out := newAnimation(size, size, avatar, nil)

	cross := image.NewRGBA(out.canvas.Bounds())
	for y := range size {
		for x := range size {
			distance := min(math.Abs(float64(x-y)), math.Abs(float64(x+y-size+1))) / math.Sqrt2
			alpha := min(1.0, max(0.0, width/2+0.5-distance))
			if width > 0 && alpha > 0 {
				intensity := uint8(255 * alpha)
				cross.SetRGBA(x, y, color.RGBA{R: intensity, A: intensity})
			}
		}
	}

	for i := range count {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		src := avatar.current()
		draw.ApproxBiLinear.Scale(out.canvas, out.canvas.Bounds(), src, src.Bounds(), draw.Src, nil)
		draw.Draw(out.canvas, out.canvas.Bounds(), cross, image.Point{}, draw.Over)

		delay := 0
		if avatar.animation != nil {
			delay = avatar.animation.Delay[i]
		}

		out.add(out.canvas.Bounds(), delay)
		avatar.advance(max(1, delay))
	}

	return out.encode()
}
