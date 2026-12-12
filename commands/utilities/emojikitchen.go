package utilities

import (
	"context"
	"fmt"
	"math/rand/v2"
	"regexp"
	"time"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

var mention = regexp.MustCompile(`^<@!?([0-9]{17,20})>$`)

func (r group) addEmojiKitchen() {
	r.Add(commands.Command{
		Name:        "emoji-kitchen",
		Category:    category,
		Aliases:     []string{"cook", "kitchen", "emojikitchen"},
		Description: "Cook up an emoji",
		Usage:       "<emoji1> <emoji2>",

		Options: discord.CommandOptions{
			commands.StringOption("first", "First emoji, or both together", true),
			commands.StringOption("second", "Second emoji", false),
		},

		Run: r.cook,
	})
}

func (r group) cook(ctx context.Context, in commands.Input) api.SendMessageData {
	first, second := in.Values["first"], in.Values["second"]
	if second == "" {
		if match := mention.FindStringSubmatch(first); match != nil {
			if in.Progress != nil {
				in.Progress(fmt.Sprintf("🧑‍🍳 Cooking <@%s>... 🍳", match[1]))

				select {
				case <-ctx.Done():
					return utils.Text("Cooking cancelled.")
				case <-time.After(time.Duration(1000+rand.IntN(4001)) * time.Millisecond):
				}
			}

			return utils.Text(fmt.Sprintf("🧑‍🍳 Finished cooking <@%s>! 🍽️", match[1]))
		}

		parts := graphemes.FromString(first)
		if parts.Next() {
			first = parts.Value()
		}
		if parts.Next() {
			second = parts.Value()
		}
	}

	if first == "" || second == "" {
		return in.MissingInput("Give me two emoji to cook.")
	}

	image, err := r.Provider.Cook(ctx, first, second)
	if err != nil {
		return utils.Text("The kitchen is closed right now. Try again later.")
	}
	if image == "" {
		return utils.Text("🧑‍🍳 No recipe found 🫨")
	}

	return api.SendMessageData{
		Content: "🧑‍🍳",
		Embeds: []discord.Embed{
			{Image: &discord.EmbedImage{URL: discord.URL(image)}},
		},
	}
}
