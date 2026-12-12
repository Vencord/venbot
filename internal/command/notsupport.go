package command

import (
	"cmp"
	"context"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/internal/media"
)

func (r *Registry) addNotSupport(support discord.ChannelID) {
	r.add(Command{
		Name:        "notsupport",
		Category:    "Support",
		Aliases:     []string{"ns", "nots"},
		Description: "Create a graphic guiding people to the correct channel (usually support)",
		Usage:       "[destination channel] [destination caption] | [origin caption]",
		GuildOnly:   true,

		Options: discord.CommandOptions{
			&discord.ChannelOption{
				OptionName:  "destination",
				Description: "Channel to suggest (defaults to the configured support channel)",
			},
			stringOption("destination-caption", "Caption above the suggested channel", false),
			stringOption("origin-caption", "Caption above the current channel", false),
		},

		ParsePrefix: notSupportArgs,
		Run: r.withImages(func(_ context.Context, in Input) api.SendMessageData {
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

func notSupport(in Input, support discord.ChannelID) api.SendMessageData {
	if !in.GuildID.IsValid() {
		return text("This command can only be used in servers")
	}

	origin := in.Channels[in.ChannelID]
	if origin.Name == "" {
		return text("I couldn't find the current channel.")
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
		return text("Choose a destination channel in this server.")
	}

	category := "No Category"
	defaultDest := "you want to be here"
	defaultOrigin := "you are here"
	if origin.ID == 1121201005456011366 {
		category = "Keine Kategorie"
		defaultDest = "du solltest hier sein"
		defaultOrigin = "du bist hier"
	}

	label := func(channel discord.Channel, caption string) media.ChannelLabel {
		return media.ChannelLabel{
			Category: cmp.Or(in.Channels[channel.ParentID].Name, category),
			Channel:  channel.Name,
			Caption:  caption,
		}
	}

	destCaption = cmp.Or(strings.TrimSpace(destCaption), defaultDest)
	originCaption = cmp.Or(strings.TrimSpace(originCaption), defaultOrigin)

	image, err := media.NotSupport(label(destination, destCaption), label(origin, originCaption))
	if err != nil {
		return text("I couldn't draw the channel graphic.")
	}

	out := file("notsupport.png", image)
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
