package bot

import (
	"context"
	"regexp"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands/utilities"
	"venbotgo/utils"
)

var lineAnchor = regexp.MustCompile(`(?i)#L\d`)

func (b *bot) autoCodePreview(ctx context.Context, msg *discord.Message) {
	if !lineAnchor.MatchString(msg.Content) {
		return
	}

	select {
	case b.work <- struct{}{}:
		defer func() {
			<-b.work
		}()
	default:
		return
	}

	content, err := utilities.CodePreview(ctx, b.registry.Provider, msg.Content)
	if err != nil || content == "" {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client := b.client.WithContext(ctx)
	_, err = client.SendMessageComplex(msg.ChannelID, api.SendMessageData{
		Content:         content,
		Reference:       &discord.MessageReference{MessageID: msg.ID},
		AllowedMentions: utils.NoMentions(),
	})
	if err != nil || !msg.GuildID.IsValid() || msg.Flags&discord.SuppressEmbeds != 0 {
		return
	}

	client.EditMessageComplex(msg.ChannelID, msg.ID, api.EditMessageData{
		Flags: new(msg.Flags | discord.SuppressEmbeds),
	})
}
