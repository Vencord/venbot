package utilities

import (
	"venbotgo/commands"
	"venbotgo/config"
)

const category = "Utilities"

type group struct {
	*commands.Registry
}

func Register(registry *commands.Registry, cfg config.Config) {
	r := group{registry}

	r.addChars()
	r.addCodePreview()
	r.addEmojiKitchen()

	if cfg.Bot.OCR {
		r.addOCR()
	}

	r.addTranslate()
	r.addWolfram(cfg)
}
