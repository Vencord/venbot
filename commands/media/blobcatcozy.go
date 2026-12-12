package media

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"

	"venbotgo/assets"
	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addBlobcatCozy() {
	r.Add(commands.Command{
		Name:        "blobcatcozy",
		Category:    category,
		Aliases:     []string{"bcc", "blobcat", "blob", "cat", "cozy"},
		Description: "you wouldn't generate a cozy blobcat",
		Usage:       "[color]",

		Options: discord.CommandOptions{
			commands.StringOption("color", "Color name, hex or decimal (default random)", false),
		},

		Run: r.WithImages(cozy),
	})
}

func cozy(_ context.Context, in commands.Input) api.SendMessageData {
	color := in.Values["color"]
	numeric := color
	if hex, ok := strings.CutPrefix(color, "#"); ok {
		numeric = "0x" + hex
	}

	if n := utils.ParseNumber(numeric); n >= 0 && n <= 0xffffff && math.Trunc(n) == n {
		color = fmt.Sprintf("#%06x", int(n))
	}

	data, err := renderCozy(color)
	if err != nil {
		return utils.Text("Invalid color. Try #ff8800 or orange.")
	}

	return utils.File("blobcatcozy.png", data)
}

func renderCozy(value string) ([]byte, error) {
	value = strings.ToLower(value)
	if value == "" {
		value = fmt.Sprintf("#%06x", rand.IntN(1<<24))
	}

	tint, err := oksvg.ParseSVGColor(value)
	if err != nil || tint == nil {
		return nil, errors.New("invalid color")
	}

	red, green, blue, _ := tint.RGBA()
	hex := fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8)
	svg := strings.ReplaceAll(assets.CozySVG, "#1a2b3c", hex)

	icon, err := oksvg.ReadIconStream(strings.NewReader(svg))
	if err != nil {
		return nil, err
	}

	const size = 512
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	icon.SetTarget(0, 0, size, size)

	scanner := rasterx.NewScannerGV(size, size, dst, dst.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)

	return utils.EncodePNG(dst)
}
