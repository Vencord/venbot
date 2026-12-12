package commands

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/utils"
)

var sourceURL string

func (r *Registry) addSource() {
	if sourceURL == "" {
		return
	}

	r.add(Command{
		Name:        "source-code",
		Category:    "Info",
		Aliases:     []string{"source"},
		Description: "Get the source code for this bot",

		Run: func(context.Context, Input) api.SendMessageData {
			return utils.Text("I am free software! You can find my Source code at " + sourceURL)
		},
	})
}
