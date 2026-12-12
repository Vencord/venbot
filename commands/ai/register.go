package ai

import (
	"venbotgo/commands"
	"venbotgo/config"
)

const category = "AI"

type group struct {
	*commands.Registry
}

func Register(registry *commands.Registry, cfg config.Config) {
	r := group{registry}

	r.addGemini(cfg)
	r.addQwen(cfg)
}
