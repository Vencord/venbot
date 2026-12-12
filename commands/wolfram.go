package commands

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/config"
	"venbotgo/utils"
)

func (r *Registry) addWolfram(cfg config.Config) {
	if cfg.Wolfram.AppID == "" {
		return
	}

	r.restricted(cfg.Wolfram.AllowedUsers, Command{
		Name:        "wolfram",
		Category:    "Misc",
		Aliases:     []string{"wa", "wolframalpha"},
		Description: "Query Wolfram Alpha for computational knowledge.",
		Usage:       "<query>",
		Raw:         true,
		Options:     discord.CommandOptions{stringOption("query", "What to calculate", true)},

		Run: func(ctx context.Context, in Input) api.SendMessageData {
			query := in.Values["query"]
			if query == "" {
				return utils.Text("What should I calculate?")
			}

			result := r.provider.Wolfram(ctx, cfg.Wolfram.AppID, query)

			return api.SendMessageData{
				Embeds: []discord.Embed{
					{
						Author: &discord.EmbedAuthor{
							Name: utils.Truncate(query, 256),
							Icon: "https://www.google.com/s2/favicons?domain=www.wolframalpha.com&sz=128",
						},
						Description: utils.CodeBlock(utils.Truncate(result, 2000)),
					},
				},
			}
		},
	})
}
