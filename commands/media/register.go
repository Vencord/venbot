package media

import (
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
)

const category = "Media"

type group struct {
	*commands.Registry
}

func Register(registry *commands.Registry, supportChannel discord.ChannelID) {
	r := group{registry}

	r.addAnti()
	r.addBlobcatCozy()
	r.addGIF()
	r.addMinky()
	r.addNotSupport(supportChannel)
}
