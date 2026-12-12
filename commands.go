package main

import (
	"venbotgo/commands"
	"venbotgo/commands/ai"
	"venbotgo/commands/games"
	"venbotgo/commands/info"
	"venbotgo/commands/media"
	"venbotgo/commands/owner"
	"venbotgo/commands/utilities"
	"venbotgo/config"
)

func newRegistry(cfg config.Config) *commands.Registry {
	r := commands.New(cfg.Bot.Prefixes)

	ai.Register(r, cfg)
	games.Register(r)
	info.Register(r)
	media.Register(r, cfg.Bot.SupportChannelID)
	owner.Register(r)
	utilities.Register(r, cfg)

	r.SortByCategory()

	return r
}
