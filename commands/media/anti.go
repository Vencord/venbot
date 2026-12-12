package media

import (
	"context"
	"image"
	"image/color"
	"math"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"golang.org/x/image/draw"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addAnti() {
	r.Add(commands.Command{
		Name:        "anti",
		Category:    category,
		Description: "Overlay ❌ over someone's avatar",
		Usage:       "<@user> [strokeWidth = 30]",

		Options: discord.CommandOptions{
			commands.UserOption(true),
			&discord.NumberOption{
				OptionName:  "width",
				Description: "Stroke width (default 30)",
				Min:         option.NewFloat(0),
				Max:         option.NewFloat(100),
			},
		},

		Menu:     "Anti",
		MenuType: discord.UserCommand,
		Run:      r.WithImages(r.anti),
	})
}

func (r group) anti(ctx context.Context, in commands.Input) api.SendMessageData {
	target := in.Target
	if target == nil {
		return utils.Text("Unknown user")
	}

	width := 30.0
	if raw := in.Values["width"]; raw != "" {
		width = utils.ParseNumber(raw)
		if math.IsNaN(width) || width < 0 || width > 100 {
			return utils.Text("Invalid stroke width (must be a number between 0 and 100)")
		}
	}

	var guild discord.GuildID
	if in.Prefix == "" {
		guild = in.GuildID
	}

	data, err := r.avatar(ctx, target, guild)
	if err != nil {
		return utils.Text("Couldn't download that avatar.")
	}

	result, err := renderAnti(ctx, data, width)
	if err != nil {
		return utils.Text("Couldn't render that avatar. Try a smaller or shorter animation.")
	}

	return utils.File("anti-"+target.Username+".gif", result)
}

func renderAnti(ctx context.Context, data []byte, width float64) ([]byte, error) {
	avatar, err := utils.ReadAvatar(data)
	if err != nil {
		return nil, err
	}

	const size = 256
	out := utils.NewAnimation(size, size, avatar, nil)

	cross := image.NewRGBA(out.Canvas.Bounds())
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

	for range avatar.FrameCount() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		src := avatar.Current()
		draw.ApproxBiLinear.Scale(out.Canvas, out.Canvas.Bounds(), src, src.Bounds(), draw.Src, nil)
		draw.Draw(out.Canvas, out.Canvas.Bounds(), cross, image.Point{}, draw.Over)

		out.AddFrame(out.Canvas.Bounds(), avatar.Delay())
		avatar.Advance()
	}

	return out.Encode()
}
