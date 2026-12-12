package commands

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/media"
)

func (r *Registry) addBlobcatCozy() {
	r.add(Command{
		Name:        "blobcatcozy",
		Category:    "Misc",
		Aliases:     []string{"bcc", "blobcat", "blob", "cat", "cozy"},
		Description: "you wouldn't generate a cozy blobcat",
		Usage:       "[color]",

		Options: discord.CommandOptions{
			stringOption("color", "Color name, hex or decimal (default random)", false),
		},

		Run: r.withImages(cozy),
	})
}

func cozy(_ context.Context, in Input) api.SendMessageData {
	color := in.Values["color"]
	numeric := color
	if hex, ok := strings.CutPrefix(color, "#"); ok {
		numeric = "0x" + hex
	}

	if n := number(numeric); n >= 0 && n <= 0xffffff && math.Trunc(n) == n {
		color = fmt.Sprintf("#%06x", int(n))
	}

	data, err := media.Cozy(color)
	if err != nil {
		return text("Invalid color. Try #ff8800 or orange.")
	}

	return file("blobcatcozy.png", data)
}
