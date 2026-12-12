package commands

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/utils"
)

func (r *Registry) addRestart() {
	r.add(Command{
		Name:        "restart",
		Category:    "Administration",
		Description: "Restart the bot",
		OwnerOnly:   true,

		Run: func(context.Context, Input) api.SendMessageData {
			return utils.Text("Restarting...")
		},
	})
}
