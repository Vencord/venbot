package support

import (
	"cmp"
	"context"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"sync"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"venbotgo/assets"
	"venbotgo/commands"
	"venbotgo/utils"
)

var notSupportTemplate = sync.OnceValues(func() (image.Image, error) {
	data, err := assets.Files.ReadFile("templates/notsupport.png")
	if err != nil {
		return nil, err
	}

	return utils.DecodeImage(data)
})

var notSupportFont = sync.OnceValues(func() (*opentype.Font, error) {
	return opentype.Parse(gomedium.TTF)
})

type channelLabel struct {
	Category string
	Channel  string
	Caption  string
}

func addNotSupport(r *commands.Registry, support discord.ChannelID) {
	r.Add(commands.Command{
		Name:        "notsupport",
		Category:    category,
		Aliases:     []string{"ns", "nots"},
		Description: "Create a graphic guiding people to the correct channel (usually support)",
		Usage:       "[destination channel] [destination caption] | [origin caption]",
		GuildOnly:   true,

		Options: discord.CommandOptions{
			&discord.ChannelOption{
				OptionName:  "destination",
				Description: "Channel to suggest (defaults to the configured support channel)",
			},
			commands.StringOption("destination-caption", "Caption above the suggested channel", false),
			commands.StringOption("origin-caption", "Caption above the current channel", false),
		},

		ParsePrefix: notSupportArgs,
		Run: r.WithImages(func(_ context.Context, in commands.Input) api.SendMessageData {
			return notSupport(in, support)
		}),
	})
}

func notSupportArgs(raw string) map[string]string {
	destination, origin, _ := strings.Cut(raw, "|")
	args := strings.Fields(destination)
	values := map[string]string{"origin-caption": strings.TrimSpace(origin)}

	if len(args) > 0 {
		values["destination"] = args[0]
		args = args[1:]
	}

	values["destination-caption"] = strings.Join(args, " ")
	return values
}

func notSupport(in commands.Input, support discord.ChannelID) api.SendMessageData {
	if !in.GuildID.IsValid() {
		return utils.Text("This command can only be used in servers")
	}

	origin := in.Channels[in.ChannelID]
	if origin.Name == "" {
		return utils.Text("I couldn't find the current channel.")
	}

	destCaption := in.Values["destination-caption"]
	originCaption := in.Values["origin-caption"]
	destination := in.Channels[support]
	if raw := in.Values["destination"]; raw != "" {
		candidate := strings.TrimPrefix(raw, "<#")
		id, _ := discord.ParseSnowflake(strings.TrimSuffix(candidate, ">"))
		if channel, ok := in.Channels[discord.ChannelID(id)]; ok || in.Prefix == "" {
			destination = channel
		} else {
			destCaption = raw + " " + destCaption
		}
	}

	if destination.Name == "" {
		return utils.Text("Choose a destination channel in this server.")
	}

	category := "No Category"
	defaultDest := "you want to be here"
	defaultOrigin := "you are here"
	if origin.ID == 1121201005456011366 {
		category = "Keine Kategorie"
		defaultDest = "du solltest hier sein"
		defaultOrigin = "du bist hier"
	}

	label := func(channel discord.Channel, caption string) channelLabel {
		return channelLabel{
			Category: cmp.Or(in.Channels[channel.ParentID].Name, category),
			Channel:  channel.Name,
			Caption:  caption,
		}
	}

	destCaption = cmp.Or(strings.TrimSpace(destCaption), defaultDest)
	originCaption = cmp.Or(strings.TrimSpace(originCaption), defaultOrigin)

	image, err := renderNotSupport(label(destination, destCaption), label(origin, originCaption))
	if err != nil {
		return utils.Text("I couldn't draw the channel graphic.")
	}

	out := utils.File("notsupport.png", image)
	out.Content = "👉 " + destination.Mention()

	if in.Prefix != "" && in.Quote != nil {
		out.Content += "\n\n-# Auto-response invoked by " + in.Sender.Mention()
		out.Reference = &discord.MessageReference{MessageID: in.Quote.ID}
		out.AllowedMentions = &api.AllowedMentions{
			Parse:       []api.AllowedMentionType{},
			RepliedUser: option.True,
		}
	}

	return out
}

func renderNotSupport(destination, origin channelLabel) ([]byte, error) {
	background, err := notSupportTemplate()
	if err != nil {
		return nil, err
	}

	typeface, err := notSupportFont()
	if err != nil {
		return nil, err
	}

	newFace := func(size float64) (font.Face, error) {
		return opentype.NewFace(typeface, &opentype.FaceOptions{
			Size: size,
			DPI:  72,
		})
	}

	category, err := newFace(12)
	if err != nil {
		return nil, err
	}
	defer category.Close()

	channel, err := newFace(16)
	if err != nil {
		return nil, err
	}
	defer channel.Close()

	caption, err := newFace(25)
	if err != nil {
		return nil, err
	}
	defer caption.Close()

	dst := image.NewRGBA(background.Bounds())
	draw.Draw(dst, dst.Bounds(), background, image.Point{}, draw.Src)

	drawLabel := func(text string, face font.Face, ink color.Color, x, y, width int) {
		d := font.Drawer{
			Dst:  dst,
			Src:  image.NewUniform(ink),
			Face: face,
			Dot:  fixed.P(x, y),
		}
		d.DrawString(utils.FitText(face, text, width))
	}

	gray := color.RGBA{R: 0x94, G: 0x9b, B: 0xa4, A: 255}
	lime := color.RGBA{G: 255, A: 255}
	red := color.RGBA{R: 255, A: 255}

	drawLabel(strings.ToUpper(destination.Category), category, gray, 18, 83, 218)
	drawLabel(destination.Channel, channel, gray, 42, 112, 163)
	drawLabel(destination.Caption, caption, lime, 120, 20, 280)

	drawLabel(strings.ToUpper(origin.Category), category, gray, 18, 215, 218)
	drawLabel(origin.Channel, channel, gray, 42, 244, 163)
	drawLabel(origin.Caption, caption, red, 220, 180, 180)

	return utils.EncodePNG(dst)
}
