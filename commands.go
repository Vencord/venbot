package main

import (
	"venbotgo/commands"
	"venbotgo/commands/ai"
	"venbotgo/commands/games"
	"venbotgo/commands/info"
	"venbotgo/commands/media"
	"venbotgo/commands/owner"
	"venbotgo/commands/support"
	"venbotgo/commands/utilities"
	"venbotgo/config"
)

func newRegistry(cfg config.Config) *commands.Registry {
	r := commands.New(cfg.Bot.Prefixes)

	ai.Register(r, cfg)
	games.Register(r)
	info.Register(r)
	media.Register(r)
	owner.Register(r)
	support.Register(r, cfg.Bot.SupportChannelID)
	utilities.Register(r, cfg)

	r.SortByCategory()

	return r
}
