package games

import (
	"context"
	"math"
	"math/rand/v2"
	"strconv"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/commands"
	"venbotgo/utils"
)

func addRoll(r *commands.Registry) {
	r.Add(commands.Command{
		Name:        "roll",
		Category:    category,
		Aliases:     []string{"dice", "die", "d", "d4", "d6", "d8", "d10", "d12", "d20"},
		Description: "Roll a die",
		Usage:       "[number of sides]",

		Options: discord.CommandOptions{
			&discord.IntegerOption{
				OptionName:  "sides",
				Description: "Number of sides (default 6)",
				Min:         option.NewInt(1),
			},
		},

		Run: roll,
	})
}

func roll(_ context.Context, in commands.Input) api.SendMessageData {
	sides := in.Values["sides"]
	switch in.Alias {
	case "d4", "d6", "d8", "d10", "d12", "d20":
		sides = in.Alias[1:]
	}
	if sides == "" {
		sides = "6"
	}

	limit := utils.ParseNumber(sides)
	if math.IsNaN(limit) || limit < 1 {
		return utils.Text("That's no valid die!")
	}

	choice := math.Floor(1 + rand.Float64()*limit)
	return utils.Text("🎲 " + strconv.FormatFloat(choice, 'f', -1, 64))
}
