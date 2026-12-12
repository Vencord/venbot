package utils

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

func dimensions(data []byte, maxPixels int) (image.Config, string, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return cfg, format, err
	}
	if cfg.Width < 1 || cfg.Height < 1 ||
		cfg.Width > 16384 || cfg.Height > 16384 ||
		cfg.Width > maxPixels/cfg.Height {
		return cfg, format, errors.New("image too large")
	}

	return cfg, format, nil
}

func DecodeImage(data []byte) (image.Image, error) {
	if _, _, err := dimensions(data, 32_000_000); err != nil {
		return nil, err
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	return src, err
}

func EncodePNG(src image.Image) ([]byte, error) {
	var out bytes.Buffer
	err := png.Encode(&out, src)
	return out.Bytes(), err
}

func Thumbnail(data []byte) ([]byte, error) {
	src, err := DecodeImage(data)
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	longest := max(w, h, 768)

	dst := image.NewRGBA(image.Rect(0, 0, max(1, w*768/longest), max(1, h*768/longest)))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	var buf bytes.Buffer
	err = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85})
	return buf.Bytes(), err
}
