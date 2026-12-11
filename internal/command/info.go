package command

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/internal/config"
)

func (r *Registry) addInfo(cfg config.Config) {
	r.add(Command{
		Name:        "help",
		Category:    "Info",
		Aliases:     []string{"theylp", "shelp", "shiglp", "yardim", "yardım", "h", "?"},
		Description: "List commands or get help for a specific command",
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

	if cfg.SourceURL != "" {
		r.add(Command{
			Name:        "source-code",
			Category:    "Info",
			Aliases:     []string{"source"},
			Description: "Get the source code for this bot",

			Run: func(context.Context, Input) api.SendMessageData {
				return text("I am free software! You can find my Source code at " + cfg.SourceURL)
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

func (r *Registry) help(_ context.Context, in Input) api.SendMessageData {
	name := strings.ToLower(in.Values["command"])
	if name == "" {
		return r.helpPage(in.Sender.ID, "All", time.Now().Add(10*time.Minute).Unix())
	}

	name = strings.TrimPrefix(name, "/")
	for _, prefix := range r.prefixes {
		name = strings.TrimPrefix(name, strings.ToLower(prefix))
	}

	cmd := r.Names[name]
	if cmd == nil {
		return text("Command `" + truncate(strings.ReplaceAll(name, "`", ""), 100) + "` not found.")
	}

	var body strings.Builder
	fmt.Fprintf(&body, "## /%s\n%s", cmd.Name, cmd.Description)
	if len(cmd.Aliases) > 0 {
		fmt.Fprintf(&body, "\n### Aliases\n`%s`", strings.Join(cmd.Aliases, "`, `"))
	}

	if len(r.prefixes) > 0 {
		prefix := in.Prefix
		if prefix == "" {
			prefix = r.prefixes[0]
		}

		fmt.Fprintf(&body, "\n### Prefix usage\n%s", codeblock(strings.TrimSpace(prefix+cmd.Name+" "+cmd.Usage)))
	}

	if len(cmd.Options) > 0 {
		body.WriteString("\n### Slash options\n")
		for _, opt := range cmd.Options {
			fmt.Fprintf(&body, " `%s`", opt.Name())
		}
	}

	if cmd.Menu != "" {
		fmt.Fprintf(&body, "\nApps menu - %s", cmd.Menu)
	}
	if cmd.Users != nil {
		body.WriteString("\nOnly available to approved users.")
	}

	return components(display(body.String()))
}

func (r *Registry) helpPage(owner discord.UserID, category string, expires int64) api.SendMessageData {
	var body strings.Builder
	if category == "All" {
		fmt.Fprintln(&body, "## All commands")
	} else {
		fmt.Fprintln(&body, "## "+category)
	}

	categories := []string{"All"}
	for _, cmd := range r.Commands {
		if !slices.Contains(categories, cmd.Category) {
			categories = append(categories, cmd.Category)
		}
		if category == "All" || cmd.Category == category {
			fmt.Fprintf(&body, "`/%s` %s\n", cmd.Name, cmd.Description)
		}
	}

	body.WriteString("\nUse `/help command` for usage and aliases.")
	if len(r.prefixes) > 0 {
		fmt.Fprintf(&body, "\nPrefixes: `%s`", strings.Join(r.prefixes, "`, `"))
	}

	var buttons discord.ActionRowComponent
	for _, label := range categories {
		id := fmt.Sprintf("help:%s:%d:%s", owner, expires, label)
		buttons = append(buttons, &discord.ButtonComponent{
			Style:    discord.SecondaryButtonStyle(),
			Label:    label,
			CustomID: discord.ComponentID(id),
			Disabled: label == category,
		})
	}

	out := components(panel("## VenbotGo", body.String()))
	for row := range slices.Chunk(buttons, 5) {
		out.Components = append(out.Components, &row)
	}

	return out
}

func (r *Registry) Button(id discord.ComponentID, user discord.UserID) (api.SendMessageData, bool) {
	parts := strings.Split(string(id), ":")
	if len(parts) == 4 && parts[0] == "help" {
		if parts[1] != user.String() {
			return text("Only the person who opened this menu can change pages."), false
		}

		expires, err := strconv.ParseInt(parts[2], 10, 64)
		if err == nil && expires > time.Now().Unix() {
			return r.helpPage(user, parts[3], expires), true
		}
	}

	return text("This menu has expired. Use /help to reopen it."), false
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

	if r.sourceURL == "" {
		return components(display(summary))
	}

	return components(display(summary), &discord.ActionRowComponent{
		&discord.ButtonComponent{
			Style: discord.LinkButtonStyle(r.sourceURL),
			Label: "Source Code",
		},
	})
}
