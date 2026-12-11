package command

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/internal/config"
)

func (r *Registry) addUtilities(cfg config.Config) {
	r.add(Command{
		Name:        "discord-status",
		Category:    "Info",
		Aliases:     []string{"dstatus", "ds"},
		Description: "Check if Discord incidents are happening",
		Run:         r.status,
	})

	r.add(Command{
		Name:        "minky",
		Category:    "Utilities",
		Aliases:     []string{"mink", "minker"},
		Description: "minker",
		Run:         r.mink,
	})

	if cfg.TranslateKey != "" {
		r.restricted(cfg, Command{
			Name:        "translate",
			Category:    "Utilities",
			Aliases:     []string{"tr", "trans", "t"},
			Description: "Translate text between languages",
			Usage:       "<text> or reply to a message. Use /translate to choose languages.",
			Raw:         true,

			Options: discord.CommandOptions{
				stringOption("text", "Text to translate", true),
				&discord.StringOption{
					OptionName:   "from",
					Description:  "Source language (default auto-detect)",
					Autocomplete: true,
				},
				&discord.StringOption{
					OptionName:   "to",
					Description:  "Target language (default English)",
					Autocomplete: true,
				},
				&discord.BooleanOption{
					OptionName:  "ephemeral",
					Description: "Only show the response to you",
				},
			},

			Menu:     "Translate to English",
			MenuType: discord.MessageCommand,
			Complete: completeLanguage,

			Run: func(ctx context.Context, in Input) api.SendMessageData {
				return r.translate(ctx, in, cfg.TranslateKey)
			},
		})
	}

	if cfg.WolframID != "" {
		r.restricted(cfg, Command{
			Name:        "wolfram",
			Category:    "Utilities",
			Aliases:     []string{"wa", "wolframalpha"},
			Description: "Query Wolfram Alpha for computational knowledge.",
			Usage:       "<query>",
			Raw:         true,
			Options:     discord.CommandOptions{stringOption("query", "What to calculate", true)},

			Run: func(ctx context.Context, in Input) api.SendMessageData {
				query := in.Values["query"]
				if query == "" {
					return text("What should I calculate?")
				}

				result := r.provider.Wolfram(ctx, cfg.WolframID, query)

				return api.SendMessageData{
					Embeds: []discord.Embed{
						{
							Author: &discord.EmbedAuthor{
								Name: truncate(query, 256),
								Icon: "https://www.google.com/s2/favicons?domain=www.wolframalpha.com&sz=128",
							},
							Description: codeblock(truncate(result, 2000)),
						},
					},
				}
			},
		})
	}

	if cfg.TenorKey != "" {
		r.restricted(cfg, Command{
			Name:        "emoji-kitchen",
			Category:    "Utilities",
			Aliases:     []string{"cook", "kitchen", "emojikitchen"},
			Description: "Cook up an emoji",
			Usage:       "<emoji1> [emoji2]",

			Options: discord.CommandOptions{
				stringOption("first", "First emoji, or both together", true),
				stringOption("second", "Second emoji", false),
			},

			Run: func(ctx context.Context, in Input) api.SendMessageData {
				return r.cook(ctx, in, cfg.TenorKey)
			},
		})
	}
}

func (r *Registry) restricted(cfg config.Config, c Command) {
	users := cfg.Access[c.Name]
	if len(users) > 0 {
		c.Users = users
		r.add(c)
	}
}

func (r *Registry) icon(name, fallback string) string {
	if emoji, ok := r.Emoji[name]; ok {
		return emoji.String()
	}

	return fallback
}

func completeLanguage(field, query string) []discord.StringChoice {
	query = strings.ToLower(query)

	var choices []discord.StringChoice
	for _, lang := range languages {
		if field == "to" && lang.code == "auto" {
			continue
		}

		if strings.Contains(strings.ToLower(lang.code+" "+lang.name), query) {
			choices = append(choices, discord.StringChoice{
				Name:  lang.flag + " " + lang.name,
				Value: lang.code,
			})
		}
	}

	return choices
}

func findLanguage(value string) language {
	for _, lang := range languages {
		if strings.EqualFold(value, lang.code) || strings.EqualFold(value, lang.name) {
			return lang
		}
	}

	return language{flag: "🏳️", name: "Unknown Language"}
}

func (r *Registry) translate(ctx context.Context, in Input, key string) api.SendMessageData {
	value := in.Values["text"]
	if value == "" && in.Quote != nil {
		value = in.Quote.Content
	}
	if value == "" {
		return text("The selected message has no content to translate.")
	}

	from, to := in.Values["from"], in.Values["to"]
	if from == "" {
		from = "auto"
	}
	if to == "" {
		to = "en"
	}

	source, target := findLanguage(from), findLanguage(to)
	if source.code == "" || target.code == "" || target.code == "auto" {
		return text("Choose a supported language from the suggestions.")
	}

	result, err := r.provider.Translate(ctx, key, value, source.code, target.code)
	if err != nil {
		return text("Couldn't translate that right now. Try again later.")
	}

	detected := findLanguage(result.Source)
	footer := fmt.Sprintf("-# %s ` %s %s ` -> ` %s %s `",
		r.icon("google_translate", "🌐"),
		detected.flag, detected.name,
		target.flag, target.name,
	)

	if length(result.Text)+length(footer) > 4000 {
		out := file("translation.txt", []byte(result.Text))
		out.Content = footer
		return out
	}

	return components(panel(result.Text, footer))
}

var mention = regexp.MustCompile(`^<@!?([0-9]{17,20})>$`)

func (r *Registry) cook(ctx context.Context, in Input, key string) api.SendMessageData {
	first, second := in.Values["first"], in.Values["second"]
	if second == "" {
		if match := mention.FindStringSubmatch(first); match != nil {
			if in.Progress != nil {
				in.Progress(fmt.Sprintf("🧑‍🍳 Cooking <@%s>... 🍳", match[1]))

				select {
				case <-ctx.Done():
					return text("Cooking cancelled.")
				case <-time.After(time.Duration(1000+rand.IntN(4001)) * time.Millisecond):
				}
			}

			return text(fmt.Sprintf("🧑‍🍳 Finished cooking <@%s>! 🍽️", match[1]))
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
		return text("Give me two emoji to cook.")
	}

	image, err := r.provider.Cook(ctx, key, first, second)
	if err != nil {
		return text("The kitchen is closed right now. Try again later.")
	}
	if image == "" {
		return text("🧑‍🍳 No recipe found 🫨")
	}

	return api.SendMessageData{
		Content: "🧑‍🍳",
		Embeds: []discord.Embed{
			{Image: &discord.EmbedImage{URL: discord.URL(image)}},
		},
	}
}

func (r *Registry) mink(ctx context.Context, _ Input) api.SendMessageData {
	data, err := r.provider.Download(ctx, "https://minky.materii.dev", 8<<20)
	if err != nil || !strings.HasPrefix(http.DetectContentType(data), "image/") {
		return text("no mink :(")
	}

	return file("mink.jpeg", data)
}
