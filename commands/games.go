package commands

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
)

func (r *Registry) addGames() {
	r.add(Command{
		Name:        "coinflip",
		Category:    "Gambling",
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

	r.add(Command{
		Name:        "roll",
		Category:    "Gambling",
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

func coinflip(_ context.Context, in Input) api.SendMessageData {
	result := "Heads"
	if rand.IntN(2) == 1 {
		result = "Tails"
	}

	reply := "🪙 " + result + "!"
	bet := strings.ToLower(in.Values["bet"])
	switch {
	case bet == "":
		return text(reply)
	case strings.HasPrefix(strings.ToLower(result), bet):
		return text(reply + " You won")
	case strings.HasPrefix("heads", bet) || strings.HasPrefix("tails", bet):
		return text(reply + " You lost")
	default:
		return text("What's a " + codeblock(bet))
	}
}

func roll(_ context.Context, in Input) api.SendMessageData {
	sides := in.Values["sides"]
	switch in.Alias {
	case "d4", "d6", "d8", "d10", "d12", "d20":
		sides = in.Alias[1:]
	}
	if sides == "" {
		sides = "6"
	}

	limit := number(sides)
	if math.IsNaN(limit) || limit < 1 {
		return text("That's no valid die!")
	}

	choice := math.Floor(1 + rand.Float64()*limit)
	return text("🎲 " + strconv.FormatFloat(choice, 'f', -1, 64))
}

func howgay(_ context.Context, in Input) api.SendMessageData {
	user := in.Sender.User
	subject := "You are"
	if in.Target != nil {
		user = in.Target.User
		subject = user.Username + " is"
	} else if in.Values["user"] != "" {
		return text("User not found")
	}

	percent := seededRandom(user.Tag()+"hg") * 100
	return text(fmt.Sprintf("🌈   %s %.2f%% gay", subject, percent))
}

// Alea's first sample depends only on the first of its three seed values.
func seededRandom(seed string) float64 {
	const scale = 1 << 32
	n := float64(0xefc8249d)

	mash := func(data string) float64 {
		for _, unit := range utf16.Encode([]rune(data)) {
			n += float64(unit)
			h := 0.02519603282416938 * n
			n = math.Trunc(h)
			h = (h - n) * n
			n = math.Trunc(h)
			n += (h - n) * scale
		}

		return float64(uint32(uint64(n))) / scale
	}

	s := mash(" ")
	mash(" ")
	mash(" ")

	s -= mash(seed)
	if s < 0 {
		s++
	}

	t := 2091639*s + 1.0/scale
	return t - math.Trunc(t)
}
