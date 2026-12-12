package media

import (
	"context"

	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/utils"
)

func (r group) avatar(
	ctx context.Context,
	target *discord.GuildUser,
	guild discord.GuildID,
) ([]byte, error) {
	url := utils.AvatarURL(target, guild)
	return r.Provider.Download(ctx, url+"?size=256", 8<<20)
}
