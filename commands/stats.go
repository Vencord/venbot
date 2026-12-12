package commands

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (r *Registry) addStats() {
	r.add(Command{
		Name:        "stats",
		Category:    "Info",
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

	version := inlineCode(revision[:min(7, len(revision))])
	if sourceURL != "" {
		version = fmt.Sprintf("[%s](%s/commit/%s)", version, sourceURL, revision)
	}
	if modified {
		version += " (modified)"
	}

	return version
}

func residentMemory() uint64 {
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/proc/self/statm")
		if err == nil {
			var total, resident uint64
			if _, err := fmt.Sscan(string(data), &total, &resident); err == nil {
				return resident * uint64(os.Getpagesize())
			}
		}
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return mem.Sys - mem.HeapReleased
}

func (r *Registry) stats(_ context.Context, in Input) api.SendMessageData {
	rows := []struct{ label, value string }{
		{"Venbot Version", buildVersion()},
		{"Go", inlineCode(runtime.Version())},
		{"Up Since", fmt.Sprintf("<t:%d:R>", r.started.Unix())},
		{"Cached Users", fmt.Sprint(in.CachedUsers)},
		{"RAM Usage", fmt.Sprintf("%.0f MB", float64(residentMemory())/(1<<20))},
	}

	lines := make([]string, len(rows))
	for i, row := range rows {
		label := fmt.Sprintf(" %-*s ", len("Venbot Version"), row.label)
		lines[i] = "**" + inlineCode(label) + "**" + embedSpaces(3) + row.value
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
