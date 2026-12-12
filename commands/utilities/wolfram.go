package utilities

import (
	"context"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/config"
	"venbotgo/utils"
)

func (r group) addWolfram(cfg config.Config) {
	if cfg.Wolfram.AppID == "" {
		return
	}

	r.AddRestricted(cfg.Wolfram.AllowedUsers, commands.Command{
		Name:        "wolfram",
		Category:    category,
		Aliases:     []string{"wa", "wolframalpha"},
		Description: "Query Wolfram Alpha for computational knowledge.",
		Usage:       "<query>",
		Raw:         true,
		Options:     discord.CommandOptions{commands.StringOption("query", "What to calculate", true)},

		Run: func(ctx context.Context, in commands.Input) api.SendMessageData {
			query := in.Values["query"]
			if query == "" {
				return utils.Text("What should I calculate?")
			}

			result := r.Provider.Wolfram(ctx, cfg.Wolfram.AppID, query)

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
