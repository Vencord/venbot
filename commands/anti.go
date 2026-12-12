package commands

import (
	"context"
	"math"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/media"
)

func (r *Registry) addAnti() {
	r.add(Command{
		Name:        "anti",
		Category:    "Misc",
		Description: "Overlay ❌ over someone's avatar",
		Usage:       "<@user> [strokeWidth = 30]",

		Options: discord.CommandOptions{
			userOption(true),
			&discord.NumberOption{
				OptionName:  "width",
				Description: "Stroke width (default 30)",
				Min:         option.NewFloat(0),
				Max:         option.NewFloat(100),
			},
		},

		Menu:     "Anti",
		MenuType: discord.UserCommand,
		Run:      r.withImages(r.anti),
	})
}

func (r *Registry) anti(ctx context.Context, in Input) api.SendMessageData {
	target := in.Target
	if target == nil {
		return text("Unknown user")
	}

	width := 30.0
	if raw := in.Values["width"]; raw != "" {
		width = number(raw)
		if math.IsNaN(width) || width < 0 || width > 100 {
			return text("Invalid stroke width (must be a number between 0 and 100)")
		}
	}

	var guild discord.GuildID
	if in.Prefix == "" {
		guild = in.GuildID
	}

	data, err := r.avatar(ctx, target, guild)
	if err != nil {
		return text("Couldn't download that avatar.")
	}

	result, err := media.Anti(ctx, data, width)
	if err != nil {
		return text("Couldn't render that avatar. Try a smaller or shorter animation.")
	}

	return file("anti-"+target.Username+".gif", result)
}
