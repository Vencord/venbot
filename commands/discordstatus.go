package commands

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"golang.org/x/text/cases"
	lang "golang.org/x/text/language"
)

func (r *Registry) addDiscordStatus() {
	r.add(Command{
		Name:        "discord-status",
		Category:    "Info",
		Aliases:     []string{"dstatus", "ds"},
		Description: "Check if discord incidents are happening",
		Run:         r.status,
	})
}

func (r *Registry) status(ctx context.Context, _ Input) api.SendMessageData {
	systems, incidents := r.provider.Status(ctx)
	if systems == nil || incidents == nil {
		return text("Can't get discord status at the moment :c")
	}

	title := cases.Title(lang.English)
	var problems []string
	for _, system := range systems {
		if system.Status == "operational" {
			continue
		}

		icon := "⚪"
		switch system.Status {
		case "degraded_performance":
			icon = "🟡"
		case "partial_outage":
			icon = "🟠"
		case "major_outage":
			icon = "🔴"
		}

		state := title.String(strings.ReplaceAll(system.Status, "_", " "))
		problems = append(problems, fmt.Sprintf("### %s %s: %s", inlineCode(icon), system.Name, state))
	}

	summary := strings.Join(problems, "\n")
	if summary == "" {
		summary = "### " + inlineCode("🟢") + " All Systems Operational"
	}

	header := "## " + r.Emoji["discord_logo"].String() + " [Discord Status](https://discordstatus.com)"
	first := panel(header, truncate(summary, 1500))

	for _, incident := range incidents {
		if incident.Status == "resolved" {
			continue
		}

		icon := "⚫"
		switch incident.Impact {
		case "maintenance", "minor":
			icon = "🟡"
		case "major":
			icon = "🟠"
		case "critical":
			icon = "🔴"
		}

		var body strings.Builder
		fmt.Fprintf(
			&body, "### %s [%s](https://discordstatus.com/incidents/%s)",
			inlineCode(icon), incident.Name, incident.ID,
		)

		body.WriteByte('\n')
		for i, update := range slices.Backward(incident.Updates) {
			if i != len(incident.Updates)-1 {
				body.WriteString("\n\n")
			}

			fmt.Fprintf(
				&body, "<t:%d:R> **%s** - %s",
				update.Created.Unix(), title.String(update.Status), update.Body,
			)
		}

		return components(first, panel("## Incidents", truncate(body.String(), 2300)))
	}

	return components(first)
}
