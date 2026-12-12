package commands

import (
	"context"
	"fmt"
	"math"
	"unicode/utf16"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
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
