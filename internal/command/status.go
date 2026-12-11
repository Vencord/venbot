package command

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"golang.org/x/text/cases"
	lang "golang.org/x/text/language"
)

func (r *Registry) status(ctx context.Context, _ Input) api.SendMessageData {
	systems, incidents := r.provider.Status(ctx)
	if len(systems) == 0 && incidents == nil {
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
	if len(systems) == 0 {
		summary = "System status unavailable."
	} else if summary == "" {
		summary = "### " + inlineCode("🟢") + " All Systems Operational"
	}

	header := "## " + r.Emoji["discord_logo"].String() + " [Discord Status](https://discordstatus.com)"
	first := panel(header, truncate(summary, 1500))
	if incidents == nil {
		return components(first, display("Incident history unavailable."))
	}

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

		for _, update := range slices.Backward(incident.Updates) {
			fmt.Fprintf(
				&body, "\n\n<t:%d:R> **%s** - %s",
				update.Created.Unix(), title.String(update.Status), update.Body,
			)
		}

		return components(first, panel("## Incidents", truncate(body.String(), 2300)))
	}

	return components(first)
}
