package games

import (
	"context"
	"fmt"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

func addHowGay(r *commands.Registry) {
	r.Add(commands.Command{
		Name:        "howgay",
		Category:    category,
		Aliases:     []string{"hg"},
		Description: "Check how gay someone is",
		Usage:       "[user (defaults to self)]",
		Options:     discord.CommandOptions{commands.UserOption(false)},
		Run:         howgay,
	})
}

func howgay(_ context.Context, in commands.Input) api.SendMessageData {
	user := in.Sender.User
	subject := "You are"
	if in.Target != nil {
		user = in.Target.User
		subject = user.Username + " is"
	} else if in.Values["user"] != "" {
		return utils.Text("User not found")
	}

	percent := utils.SeededRandom(user.Tag()+"hg") * 100
	return utils.Text(fmt.Sprintf("🌈   %s %.2f%% gay", subject, percent))
}
