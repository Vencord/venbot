package commands

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (r *Registry) addHelp() {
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
	query := in.Values["command"]
	if query == "" {
		return r.HelpPage(in.GuildID, in.Invocation(), 0, false)
	}

	name := strings.ToLower(query)
	cmd := r.Names[name]
	if cmd == nil {
		for _, prefix := range append([]string{in.Prefix, "/"}, r.prefixes...) {
			if rest, ok := strings.CutPrefix(name, strings.ToLower(prefix)); ok && r.Names[rest] != nil {
				cmd = r.Names[rest]
				break
			}
		}
	}

	if cmd == nil {
		return components(display("Command " + inlineCode(truncate(query, 100)) + " not found."))
	}

	title := strings.ToUpper(cmd.Name[:1]) + cmd.Name[1:]
	items := []discord.Component{
		display("## " + title),
		display(r.description(cmd, in.GuildID)),
		&discord.SeparatorComponent{Divider: true},
	}

	if len(cmd.Aliases) > 0 {
		items = append(items, display("### Aliases\n"+codeList(cmd.Aliases)))
	}

	if in.Prefix != "" && cmd.Usage != "" {
		usage := in.Prefix + cmd.Name + " " + cmd.Usage
		items = append(items, display("### Usage\n"+codeblock(usage)))
	}

	if in.Prefix == "" {
		var usage strings.Builder
		fmt.Fprintf(&usage, "/%s", cmd.Name)
		for _, opt := range cmd.Options {
			fmt.Fprintf(&usage, " %s:", opt.Name())
		}

		items = append(items, display("### Usage\n"+codeblock(usage.String())))
		if cmd.Menu != "" {
			items = append(items, display("Apps menu - "+cmd.Menu))
		}
	}

	if cmd.OwnerOnly {
		items = append(items, largeSeparator(true), display("Only available to the bot owner."))
	} else if cmd.Users != nil {
		items = append(items, largeSeparator(true), display("Only available to approved users."))
	}

	return components(&discord.ContainerComponent{Components: items})
}

func codeList(values []string) string {
	codes := make([]string, len(values))
	for i, value := range values {
		codes[i] = inlineCode(value)
	}

	return strings.Join(codes, ", ")
}

func largeSeparator(divider bool) *discord.SeparatorComponent {
	return &discord.SeparatorComponent{
		Spacing: discord.SeparatorComponentSpacingLargePadding,
		Divider: divider,
	}
}

func (r *Registry) HelpPages() int {
	return len(r.categories)
}

func (r *Registry) HelpPage(guild discord.GuildID, invocation string, page int, expired bool) api.SendMessageData {
	hint := "Use `" + invocation + " <command>` for more information on a specific command!"
	var items []discord.Component

	if page == 0 {
		description := hint
		if len(r.prefixes) > 0 {
			label := "My prefixes are "
			if len(r.prefixes) == 1 {
				label = "My prefix is "
			}

			description = label + codeList(r.prefixes) + ".\n" + hint
		}

		if sourceURL != "" {
			description += "\n\nYou can find my source code [here](" + sourceURL + ")."
		}

		items = append(items, display("# Help Menu"), display(description))
	} else {
		category := r.categories[page-1]
		items = append(items,
			display("# "+category+" Commands"),
			display(r.commandList(category, guild)),
			largeSeparator(false),
			display(hint),
		)
	}

	jump := &discord.StringSelectComponent{
		CustomID:    "paginator:go-to",
		Placeholder: "Jump to category",
		Disabled:    expired,
	}
	for i, category := range r.categories {
		jump.Options = append(jump.Options, discord.SelectOption{
			Label: category + " Commands",
			Value: strconv.Itoa(i),
		})
	}

	items = append(items, largeSeparator(true), &discord.ActionRowComponent{jump})
	if !expired {
		items = append(items, largeSeparator(true), r.navigation(page))
	}

	if page != 0 {
		items = append(items, display(fmt.Sprintf("-# Page %d/%d", page, r.HelpPages())))
	}

	return components(&discord.ContainerComponent{
		AccentColor: 0x5865f2,
		Components:  items,
	})
}

func (r *Registry) description(cmd *Command, guild discord.GuildID) string {
	if cmd.Name != "translate" {
		return cmd.Description
	}

	id := r.translateIDs[guild]
	if !id.IsValid() {
		id = r.translateIDs[0]
	}

	link := "/translate"
	if id.IsValid() {
		link = fmt.Sprintf("</translate:%s>", id)
	}

	return cmd.Description + ". If you want to change the language, use " + link
}

func (r *Registry) commandList(category string, guild discord.GuildID) string {
	width := 0
	var commands []*Command
	for _, cmd := range r.Commands {
		if cmd.Category == category {
			width = max(width, len(cmd.Name)+1)
			commands = append(commands, cmd)
		}
	}

	rows := make([]string, len(commands))
	for i, cmd := range commands {
		padding := ""
		if i == 0 {
			padding = "\u200b"
		}

		rows[i] = fmt.Sprintf("`%s %-*s`%s%s", padding, width, cmd.Name, embedSpaces(3), r.description(cmd, guild))
	}

	return strings.Join(rows, "\n")
}

func (r *Registry) navigation(page int) *discord.ActionRowComponent {
	button := func(action, icon string, disabled bool) *discord.ButtonComponent {
		emoji := r.Emoji["nav_"+icon]

		return &discord.ButtonComponent{
			CustomID: discord.ComponentID("paginator:" + action),
			Style:    discord.SecondaryButtonStyle(),
			Emoji:    &discord.ComponentEmoji{ID: emoji.ID, Name: emoji.Name},
			Disabled: disabled,
		}
	}

	last := page == r.HelpPages()
	return &discord.ActionRowComponent{
		button("first", "first_page", page == 0),
		button("prev", "chevron_left", page == 0),
		button("go-to-modal", "dots", r.HelpPages() == 1),
		button("next", "chevron_right", last),
		button("last", "last_page", last),
	}
}
