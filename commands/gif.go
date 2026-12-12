package commands

import (
	"context"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/media"
)

func (r *Registry) addGIF() {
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
		Run:         r.withImages(r.gif),
	})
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

func (r *Registry) gif(ctx context.Context, in Input) api.SendMessageData {
	template := in.Values["template"]
	switch template {
	case "hammer", "talking", "jumpscare":
	default:
		return text("Available templates: hammer, talking, jumpscare")
	}

	target := in.Target
	if target == nil && in.Values["user"] == "" {
		target = &in.Sender
		if in.Quote != nil {
			target = &discord.GuildUser{User: in.Quote.Author}
		}
	}

	if target == nil {
		return text("Unknown user")
	}

	data, err := r.avatar(ctx, target, in.GuildID)
	if err != nil {
		return text("Couldn't download that avatar.")
	}

	reverse := in.Values["reverse"] == "true"
	name, result, err := media.GIF(ctx, data, template, target.Username, reverse)
	if err != nil {
		return text("Couldn't render that avatar. Try a smaller or shorter animation.")
	}

	return file(name, result)
}
