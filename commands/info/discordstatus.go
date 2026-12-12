package info

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addDiscordStatus() {
	r.Add(commands.Command{
		Name:        "discord-status",
		Category:    category,
		Aliases:     []string{"dstatus", "ds"},
		Description: "Check if discord incidents are happening",
		Run:         r.status,
	})
}

func (r group) status(ctx context.Context, _ commands.Input) api.SendMessageData {
	systems, incidents := r.Provider.Status(ctx)
	if systems == nil || incidents == nil {
		return utils.Text("Can't get discord status at the moment :c")
	}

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

		state := utils.ToTitleCase(strings.ReplaceAll(system.Status, "_", " "))
		problems = append(problems, fmt.Sprintf("### %s %s: %s", utils.InlineCode(icon), system.Name, state))
	}

	summary := strings.Join(problems, "\n")
	if summary == "" {
		summary = "### " + utils.InlineCode("🟢") + " All Systems Operational"
	}

	header := "## " + r.Emoji["discord_logo"].String() + " [Discord Status](https://discordstatus.com)"
	first := utils.Panel(header, utils.Truncate(summary, 1500))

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
			utils.InlineCode(icon), incident.Name, incident.ID,
		)

		body.WriteByte('\n')
		for i, update := range slices.Backward(incident.Updates) {
			if i != len(incident.Updates)-1 {
				body.WriteString("\n\n")
			}

			fmt.Fprintf(
				&body, "<t:%d:R> **%s** - %s",
				update.Created.Unix(), utils.ToTitleCase(update.Status), update.Body,
			)
		}

		return utils.Components(first, utils.Panel("## Incidents", utils.Truncate(body.String(), 2300)))
	}

	return utils.Components(first)
}
