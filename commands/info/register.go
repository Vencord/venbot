package info

import "venbotgo/commands"

const category = "Info"

type group struct {
	*commands.Registry
}

func Register(registry *commands.Registry) {
	r := group{registry}

	r.addDiscordStatus()
	r.addHelp()
	r.addIntl()
	r.addSource()
	r.addStats()
}
