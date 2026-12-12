package info

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addStats() {
	r.Add(commands.Command{
		Name:        "stats",
		Category:    category,
		Aliases:     []string{"info", "st"},
		Description: "Display information about the bot",
		Run:         r.stats,
	})
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "local build"
	}

	var revision string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	if revision == "" {
		return "local build"
	}

	version := utils.InlineCode(revision[:min(7, len(revision))])
	if sourceURL != "" {
		version = fmt.Sprintf("[%s](%s/commit/%s)", version, sourceURL, revision)
	}
	if modified {
		version += " (modified)"
	}

	return version
}

func (r group) stats(_ context.Context, in commands.Input) api.SendMessageData {
	rows := []struct{ label, value string }{
		{"Venbot Version", buildVersion()},
		{"Go", utils.InlineCode(runtime.Version())},
		{"Up Since", fmt.Sprintf("<t:%d:R>", r.Started.Unix())},
		{"Cached Users", fmt.Sprint(in.CachedUsers)},
		{"RAM Usage", fmt.Sprintf("%.0f MB", float64(utils.ResidentMemory())/(1<<20))},
	}

	lines := make([]string, len(rows))
	for i, row := range rows {
		label := fmt.Sprintf(" %-*s ", len("Venbot Version"), row.label)
		lines[i] = "**" + utils.InlineCode(label) + "**" + utils.EmbedSpaces(3) + row.value
	}

	out := api.SendMessageData{
		Embeds: []discord.Embed{
			{
				Author: &discord.EmbedAuthor{
					Name: r.BotUser.Username,
					Icon: discord.URL(r.BotUser.AvatarURL() + "?size=128"),
				},
				Description: strings.Join(lines, "\n"),
			},
		},
	}

	if sourceURL != "" {
		out.Components = discord.TopLevelComponents{
			&discord.ActionRowComponent{
				&discord.ButtonComponent{
					Style: discord.LinkButtonStyle(sourceURL),
					Label: "Source Code",
				},
			},
		}
	}

	return out
}
