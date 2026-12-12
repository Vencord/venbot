package commands

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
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

func (r *Registry) avatar(ctx context.Context, target *discord.GuildUser, guild discord.GuildID) ([]byte, error) {
	url := target.AvatarURL()
	if target.Member != nil && target.Member.Avatar != "" && guild.IsValid() {
		member := *target.Member
		member.User = target.User
		url = member.AvatarURL(guild)
	}

	return r.provider.Download(ctx, url+"?size=256", 8<<20)
}
