package command

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

var sourceURL string

func (r *Registry) addInfo() {
	r.add(Command{
		Name:        "help",
		Category:    "Info",
		Aliases:     []string{"theylp", "shelp", "shiglp", "yardim", "yardım", "h", "?"},
		Description: "List all commands or get help for a specific command",
		Usage:       "[command]",

		Options: discord.CommandOptions{
			&discord.StringOption{
				OptionName:   "command",
				Description:  "Command or alias",
				Autocomplete: true,
			},
		},

		Complete: r.completeHelp,
		Run:      r.help,
	})

	r.add(Command{
		Name:        "stats",
		Category:    "Info",
		Aliases:     []string{"info", "st"},
		Description: "Display information about the bot",
		Run:         r.stats,
	})

	if sourceURL != "" {
		r.add(Command{
			Name:        "source-code",
			Category:    "Info",
			Aliases:     []string{"source"},
			Description: "Get the source code for this bot",

			Run: func(context.Context, Input) api.SendMessageData {
				return text("I am free software! You can find my Source code at " + sourceURL)
			},
		})
	}
}

func (r *Registry) completeHelp(_, query string) []discord.StringChoice {
	var choices []discord.StringChoice
	query = strings.ToLower(query)

	for _, cmd := range r.Commands {
		if strings.Contains(cmd.Name, query) || slices.Contains(cmd.Aliases, query) {
			choices = append(choices, discord.StringChoice{Name: cmd.Name, Value: cmd.Name})
		}
	}

	return choices
}

func (r *Registry) stats(context.Context, Input) api.SendMessageData {
	revision := "local build"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = setting.Value[:min(len(setting.Value), 12)]
			case "vcs.modified":
				if setting.Value == "true" {
					revision += " (modified)"
				}
			}
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	summary := fmt.Sprintf(
		"## VenbotGo\nBuild `%s`\nGo `%s %s/%s`\nUp since <t:%d:R>\nHeap in use %.1f MiB\nCommands %d",
		revision,
		runtime.Version(),
		runtime.GOOS,
		runtime.GOARCH,
		r.started.Unix(),
		float64(mem.Alloc)/(1<<20),
		len(r.Commands),
	)

	if sourceURL == "" {
		return components(display(summary))
	}

	return components(display(summary), &discord.ActionRowComponent{
		&discord.ButtonComponent{
			Style: discord.LinkButtonStyle(sourceURL),
			Label: "Source Code",
		},
	})
}
