package commands

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/utils"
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
			return utils.Text("Image processing timed out.")
		}
	}
}

func (r *Registry) avatar(
	ctx context.Context,
	target *discord.GuildUser,
	guild discord.GuildID,
) ([]byte, error) {
	url := utils.AvatarURL(target, guild)
	return r.provider.Download(ctx, url+"?size=256", 8<<20)
}

func (r *Registry) thumbnail(ctx context.Context, file discord.Attachment) ([]byte, error) {
	src, err := utils.ThumbnailURL(file)
	if err != nil {
		return nil, err
	}

	select {
	case r.images <- struct{}{}:
		defer func() {
			<-r.images
		}()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	data, err := r.provider.Download(ctx, src, 8<<20)
	if err != nil {
		return nil, err
	}

	return utils.Thumbnail(data)
}
