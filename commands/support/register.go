package support

import (
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
)

const category = "Support"

func Register(r *commands.Registry, supportChannel discord.ChannelID) {
	addNotSupport(r, supportChannel)
}
