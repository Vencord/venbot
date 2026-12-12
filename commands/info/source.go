package info

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/commands"
	"venbotgo/utils"
)

var sourceURL string

func (r group) addSource() {
	if sourceURL == "" {
		return
	}

	r.Add(commands.Command{
		Name:        "source-code",
		Category:    category,
		Aliases:     []string{"source"},
		Description: "Get the source code for this bot",

		Run: func(context.Context, commands.Input) api.SendMessageData {
			return utils.Text("I am free software! You can find my Source code at " + sourceURL)
		},
	})
}
