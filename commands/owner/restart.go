package owner

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/commands"
	"venbotgo/utils"
)

func addRestart(r *commands.Registry) {
	r.Add(commands.Command{
		Name:        "restart",
		Category:    category,
		Description: "Restart the bot",
		OwnerOnly:   true,

		Run: func(context.Context, commands.Input) api.SendMessageData {
			return utils.Text("Restarting...")
		},
	})
}
