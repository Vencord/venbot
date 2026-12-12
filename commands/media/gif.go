package media

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"math"
	"strings"
	"sync"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/image/draw"

	"venbotgo/assets"
	"venbotgo/commands"
	"venbotgo/utils"
)

var hammer = sync.OnceValues(func() (*template, error) {
	return loadTemplate("hammer")
})

var talking = sync.OnceValues(func() (*template, error) {
	return loadTemplate("talking")
})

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

func (r group) addGIF() {
	r.Add(commands.Command{
		Name:        "gif",
		Category:    category,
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
			commands.UserOption(false),
			&discord.BooleanOption{
				OptionName:  "reverse",
				Description: "Play the template backwards",
			},
		},

		ParsePrefix: gifArgs,
		Run:         r.WithImages(r.gif),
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

func (r group) gif(ctx context.Context, in commands.Input) api.SendMessageData {
	template := in.Values["template"]
	switch template {
	case "hammer", "talking", "jumpscare":
	default:
		return utils.Text("Available templates: hammer, talking, jumpscare")
	}

	target := in.Target
	if target == nil && in.Values["user"] == "" {
		target = &in.Sender
		if in.Quote != nil {
			target = &discord.GuildUser{User: in.Quote.Author}
		}
	}

	if target == nil {
		return utils.Text("Unknown user")
	}

	data, err := r.avatar(ctx, target, in.GuildID)
	if err != nil {
		return utils.Text("Couldn't download that avatar.")
	}

	reverse := in.Values["reverse"] == "true"
	name, result, err := renderGIF(ctx, data, template, target.Username, reverse)
	if err != nil {
		return utils.Text("Couldn't render that avatar. Try a smaller or shorter animation.")
	}

	return utils.File(name, result)
}

func loadTemplate(name string) (*template, error) {
	dir := "templates/" + name + "/"
	data, err := assets.Files.ReadFile(dir + "config.json")
	if err != nil {
		return nil, err
	}

	var t template
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}

	for i := range t.Frames {
		file, err := assets.Files.Open(fmt.Sprintf("%sframe-%d.png", dir, i))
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

func renderGIF(ctx context.Context, data []byte, name, user string, reverse bool) (string, []byte, error) {
	avatar, err := utils.ReadAvatar(data)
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

	out := utils.NewAnimation(t.Width, t.Height, avatar, t.images)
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
		draw.Draw(out.Canvas, out.Canvas.Bounds(), frame, frame.Bounds().Min, draw.Src)

		src := avatar.Current()
		draw.ApproxBiLinear.Scale(out.Canvas, target, src, src.Bounds(), draw.Over, nil)

		out.AddFrame(out.Canvas.Bounds(), t.Delay/10)
		avatar.Advance()
	}

	result, err := out.Encode()
	return fmt.Sprintf(t.Filename, user) + ".gif", result, err
}

func jumpscare(ctx context.Context, avatar *utils.Avatar, reverse bool) ([]byte, error) {
	const size = 400
	start, end, exponent := 10.0, 400.0, 1.015
	if reverse {
		start, end, exponent = end, start, 1/exponent
	}

	out := utils.NewAnimation(size, size, avatar, nil)
	for w := start; w >= min(start, end) && w <= max(start, end); w = math.Pow(w, exponent) {
		width := int(math.Round(w))
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		offset := (size - width) / 2
		target := image.Rect(offset, offset, offset+width, offset+width)

		src := avatar.Current()
		draw.ApproxBiLinear.Scale(out.Canvas, target, src, src.Bounds(), draw.Src, nil)

		out.AddFrame(target, 3)
		avatar.Advance()
	}

	return out.Encode()
}
