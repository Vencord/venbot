package command

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/internal/media"
)

func (r *Registry) withImages(run Handler) Handler {
	return func(ctx context.Context, in Input) api.SendMessageData {
		select {
		case r.images <- struct{}{}:
			defer func() {
				<-r.images
			}()

			return run(ctx, in)
		case <-ctx.Done():
			return text("Image processing timed out.")
		}
	}
}

func (r *Registry) addMedia() {
	r.add(Command{
		Name:        "blobcatcozy",
		Category:    "Misc",
		Aliases:     []string{"bcc", "blobcat", "blob", "cat", "cozy"},
		Description: "you wouldn't generate a cozy blobcat",
		Usage:       "[color]",
		Options:     discord.CommandOptions{stringOption("color", "Color name, hex or decimal (default random)", false)},
		Run:         r.withImages(cozy),
	})

	r.add(Command{
		Name:        "gif",
		Category:    "Misc",
		Description: "Insert a user's avatar into a gif template",
		Usage:       "<template (one of: hammer | talking | jumpscare)> [-reverse] <@user>",

		Options: discord.CommandOptions{
			&discord.StringOption{
				OptionName:  "template",
				Description: "Template to render",
				Required:    true,
				Choices: []discord.StringChoice{
					{Name: "hammer", Value: "hammer"},
					{Name: "talking", Value: "talking"},
					{Name: "jumpscare", Value: "jumpscare"},
				},
			},
			userOption(false),
			&discord.BooleanOption{OptionName: "reverse", Description: "Play the template backwards"},
		},

		ParsePrefix: gifArgs,
		Run:         r.withImages(r.avatar),
	})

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
		Run:      r.withImages(r.avatar),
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

func gifArgs(raw string) map[string]string {
	values := make(map[string]string)
	for i, arg := range strings.Fields(raw) {
		if i > 2 {
			break
		}

		if i == 0 {
			values["template"] = arg
			continue
		}

		switch arg {
		case "-reverse", "--reverse", "-r":
			values["reverse"] = "true"
		default:
			if values["user"] == "" {
				values["user"] = arg
			}
		}
	}

	return values
}

func (r *Registry) avatar(ctx context.Context, in Input) api.SendMessageData {
	target := in.Target
	template := in.Values["template"]
	width := 30.0

	if in.Alias == "gif" {
		switch template {
		case "hammer", "talking", "jumpscare":
		default:
			return text("Available templates: hammer, talking, jumpscare")
		}

		if target == nil && in.Values["user"] == "" {
			target = &in.Sender
			if in.Quote != nil {
				target = &discord.GuildUser{User: in.Quote.Author}
			}
		}
	}

	if target == nil {
		return text("Unknown user")
	}

	if raw := in.Values["width"]; raw != "" {
		width = number(raw)
		if math.IsNaN(width) || width < 0 || width > 100 {
			return text("Invalid stroke width (must be a number between 0 and 100)")
		}
	}

	url := target.AvatarURL()
	if (in.Alias == "gif" || in.Prefix == "") && target.Member != nil && target.Member.Avatar != "" && in.GuildID.IsValid() {
		member := *target.Member
		member.User = target.User
		url = member.AvatarURL(in.GuildID)
	}

	data, err := r.provider.Download(ctx, url+"?size=256", 8<<20)
	if err != nil {
		return text("Couldn't download that avatar.")
	}

	var name string
	var result []byte
	if in.Alias == "gif" {
		name, result, err = media.GIF(ctx, data, template, target.Username, in.Values["reverse"] == "true")
	} else {
		result, err = media.Anti(ctx, data, width)
		name = "anti-" + target.Username + ".gif"
	}

	if err != nil {
		return text("Couldn't render that avatar. Try a smaller or shorter animation.")
	}

	return file(name, result)
}
