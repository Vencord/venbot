package games

import (
	"context"
	"math/rand/v2"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

func addCoinflip(r *commands.Registry) {
	r.Add(commands.Command{
		Name:        "coinflip",
		Category:    category,
		Aliases:     []string{"cf", "coin", "flip"},
		Description: "Heads or tails?",
		Usage:       "[bet]>",

		Options: discord.CommandOptions{
			&discord.StringOption{
				OptionName:  "bet",
				Description: "Guess the outcome",
				Choices: []discord.StringChoice{
					{Name: "Heads", Value: "heads"},
					{Name: "Tails", Value: "tails"},
				},
			},
		},

		Run: coinflip,
	})
}

func coinflip(_ context.Context, in commands.Input) api.SendMessageData {
	result := "Heads"
	if rand.IntN(2) == 1 {
		result = "Tails"
	}

	reply := "🪙 " + result + "!"
	bet := strings.ToLower(in.Values["bet"])
	switch {
	case bet == "":
		return utils.Text(reply)
	case strings.HasPrefix(strings.ToLower(result), bet):
		return utils.Text(reply + " You won")
	case strings.HasPrefix("heads", bet) || strings.HasPrefix("tails", bet):
		return utils.Text(reply + " You lost")
	default:
		return utils.Text("What's a " + utils.CodeBlock(bet))
	}
}
