package commands

import (
	"context"
	"fmt"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/utils"
)

func (r *Registry) addHowGay() {
	r.add(Command{
		Name:        "howgay",
		Category:    "Misc",
		Aliases:     []string{"hg"},
		Description: "Check how gay someone is",
		Usage:       "[user (defaults to self)]",
		Options:     discord.CommandOptions{userOption(false)},
		Run:         howgay,
	})
}

func howgay(_ context.Context, in Input) api.SendMessageData {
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
