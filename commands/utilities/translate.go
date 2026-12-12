package utilities

import (
	"context"
	"fmt"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addTranslate() {
	r.Add(commands.Command{
		Name:        "translate",
		Category:    category,
		Aliases:     []string{"tr", "trans", "t"},
		Description: "Translate text between languages",
		Usage:       "<text>",
		Raw:         true,

		Options: discord.CommandOptions{
			commands.StringOption("text", "The text to translate", true),
			&discord.StringOption{
				OptionName:   "from",
				Description:  "The source language (default: auto-detect)",
				Autocomplete: true,
			},
			&discord.StringOption{
				OptionName:   "to",
				Description:  "The target language (default: English)",
				Autocomplete: true,
			},
			&discord.BooleanOption{
				OptionName:  "ephemeral",
				Description: "Whether the response should be ephemeral (only visible to you)",
			},
		},

		Menu:     "Translate to English",
		MenuType: discord.MessageCommand,
		Complete: completeLanguage,

		Run: r.translate,
	})
}

func completeLanguage(_, query string, _ bool) []discord.StringChoice {
	query = strings.ToLower(query)

	var choices []discord.StringChoice
	for _, lang := range languages {
		if strings.Contains(lang.code, query) || strings.Contains(strings.ToLower(lang.name), query) {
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

func (r group) translate(ctx context.Context, in commands.Input) api.SendMessageData {
	value := in.Values["text"]
	if value == "" && in.Quote != nil {
		value = in.Quote.Content
	}
	if value == "" {
		return in.MissingInput("The selected message has no content to translate.")
	}

	from, to := in.Values["from"], in.Values["to"]
	if from == "" {
		from = "auto"
	}
	if to == "" {
		to = "en"
	}

	source, target := findLanguage(from), findLanguage(to)
	if source.code == "" || target.code == "" {
		return utils.Text("Choose a supported language from the suggestions.")
	}

	result, err := r.Provider.Translate(ctx, value, source.code, target.code)
	if err != nil {
		return utils.Text("Couldn't translate that right now. Try again later.")
	}

	detected := findLanguage(result.Source)
	footer := fmt.Sprintf(
		"-# %s %s -> %s",
		r.Emoji["google_translate"].String(),
		utils.InlineCode(" "+detected.flag+" "+detected.name+" "),
		utils.InlineCode(" "+target.flag+" "+target.name+" "),
	)

	if utils.UTF16Len(result.Text)+utils.UTF16Len(footer) > 4000 {
		out := utils.File("translation.txt", []byte(result.Text))
		out.Content = footer
		return out
	}

	return utils.Components(utils.Panel(result.Text, footer))
}
