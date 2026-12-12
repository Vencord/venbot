package commands

import (
	"context"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
)

func (r *Registry) addOwnerCommands() {
	r.add(Command{
		Name:        "restart",
		Category:    "Administration",
		Description: "Restart the bot",
		OwnerOnly:   true,

		Run: func(context.Context, Input) api.SendMessageData {
			return text("Restarting...")
		},
	})

	r.add(Command{
		Name:        "say",
		Category:    "Administration",
		Description: "Send a message as the bot",
		Usage:       "<content> (optionally reply to a message)",
		OwnerOnly:   true,
		Raw:         true,

		Options: discord.CommandOptions{
			&discord.StringOption{
				OptionName:  "content",
				Description: "Message to send",
				Required:    true,
				MaxLength:   option.NewInt(2000),
			},
			stringOption("reply-to", "ID of a message in this channel to reply to", false),
		},

		Run: say,
	})
}

func say(_ context.Context, in Input) api.SendMessageData {
	content := in.Values["content"]
	if strings.TrimSpace(content) == "" || length(content) > 2000 {
		return text("Provide a message of up to 2000 characters.")
	}

	out := api.SendMessageData{
		Content: content,
		AllowedMentions: &api.AllowedMentions{
			Parse:       []api.AllowedMentionType{api.AllowUserMention},
			RepliedUser: option.True,
		},
	}

	if reply := in.Values["reply-to"]; reply != "" {
		id, err := discord.ParseSnowflake(reply)
		if err != nil || !id.IsValid() {
			return text("Provide a message ID to reply to.")
		}

		out.Reference = &discord.MessageReference{MessageID: discord.MessageID(id)}
	} else if in.Quote != nil {
		out.Reference = &discord.MessageReference{MessageID: in.Quote.ID}
	}

	return out
}
