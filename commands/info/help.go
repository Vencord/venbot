package info

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

type HelpMenu struct {
	group
	categories []helpCategory
}

type helpCategory struct {
	name     string
	commands []*commands.Command
}

func (r group) addHelp() {
	r.Add(commands.Command{
		Name:        "help",
		Category:    category,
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

func (r group) completeHelp(_, query string, isOwner bool) []discord.StringChoice {
	var choices []discord.StringChoice
	query = strings.ToLower(query)

	for _, cmd := range r.Commands {
		if cmd.OwnerOnly && !isOwner {
			continue
		}

		if strings.Contains(cmd.Name, query) || slices.Contains(cmd.Aliases, query) {
			choices = append(choices, discord.StringChoice{Name: cmd.Name, Value: cmd.Name})
		}
	}

	return choices
}

func (r group) help(_ context.Context, in commands.Input) api.SendMessageData {
	query := in.Values["command"]
	if query == "" {
		menu := NewHelpMenu(r.Registry, in.IsOwner)
		return menu.Page(in.GuildID, in.Invocation(), 0, false)
	}

	name := strings.ToLower(query)
	cmd := r.Names[name]
	if cmd == nil {
		for _, prefix := range append([]string{in.Prefix, "/"}, r.Prefixes...) {
			if rest, ok := strings.CutPrefix(name, strings.ToLower(prefix)); ok && r.Names[rest] != nil {
				cmd = r.Names[rest]
				break
			}
		}
	}

	if cmd == nil {
		name := utils.InlineCode(utils.Truncate(query, 100))
		return utils.Components(utils.Display("Command " + name + " not found."))
	}

	title := strings.ToUpper(cmd.Name[:1]) + cmd.Name[1:]
	items := []discord.Component{
		utils.Display("## " + title),
		utils.Display(r.description(cmd, in.GuildID)),
		&discord.SeparatorComponent{Divider: true},
	}

	if len(cmd.Aliases) > 0 {
		items = append(items, utils.Display("### Aliases\n"+utils.CodeList(cmd.Aliases)))
	}

	if in.Prefix != "" && cmd.Usage != "" {
		usage := in.Prefix + cmd.Name + " " + cmd.Usage
		items = append(items, utils.Display("### Usage\n"+utils.CodeBlock(usage)))
	}

	if in.Prefix == "" {
		var usage strings.Builder
		fmt.Fprintf(&usage, "/%s", cmd.Name)
		for _, opt := range cmd.Options {
			fmt.Fprintf(&usage, " %s:", opt.Name())
		}

		items = append(items, utils.Display("### Usage\n"+utils.CodeBlock(usage.String())))
		if cmd.Menu != "" {
			items = append(items, utils.Display("Apps menu - "+cmd.Menu))
		}
	}

	if cmd.OwnerOnly {
		items = append(items, utils.LargeSeparator(true), utils.Display("Only available to the bot owner."))
	} else if cmd.Users != nil {
		items = append(items, utils.LargeSeparator(true), utils.Display("Only available to approved users."))
	}

	return utils.Components(&discord.ContainerComponent{Components: items})
}

func NewHelpMenu(registry *commands.Registry, isOwner bool) HelpMenu {
	menu := HelpMenu{group: group{registry}}
	for _, cmd := range registry.Commands {
		if cmd.OwnerOnly && !isOwner {
			continue
		}

		count := len(menu.categories)
		if count == 0 || menu.categories[count-1].name != cmd.Category {
			menu.categories = append(menu.categories, helpCategory{name: cmd.Category})
		}

		category := &menu.categories[len(menu.categories)-1]
		category.commands = append(category.commands, cmd)
	}

	return menu
}

func (m HelpMenu) PageCount() int {
	return len(m.categories)
}

func (m HelpMenu) Page(
	guild discord.GuildID,
	invocation string,
	page int,
	expired bool,
) api.SendMessageData {
	hint := "Use `" + invocation + " <command>` for more information on a specific command!"
	var items []discord.Component

	if page == 0 {
		description := hint
		if len(m.Prefixes) > 0 {
			label := "My prefixes are "
			if len(m.Prefixes) == 1 {
				label = "My prefix is "
			}

			description = label + utils.CodeList(m.Prefixes) + ".\n" + hint
		}

		if sourceURL != "" {
			description += "\n\nYou can find my source code [here](" + sourceURL + ")."
		}

		items = append(items, utils.Display("# Help Menu"), utils.Display(description))
	} else {
		category := m.categories[page-1]
		items = append(items,
			utils.Display("# "+category.name),
			utils.Display(m.commandList(category, guild)),
			utils.LargeSeparator(false),
			utils.Display(hint),
		)
	}

	jump := &discord.StringSelectComponent{
		CustomID:    "paginator:go-to",
		Placeholder: "Jump to category",
		Disabled:    expired,
	}
	for i, category := range m.categories {
		jump.Options = append(jump.Options, discord.SelectOption{
			Label: category.name,
			Value: strconv.Itoa(i),
		})
	}

	items = append(items, utils.LargeSeparator(true), &discord.ActionRowComponent{jump})
	if !expired {
		items = append(items, utils.LargeSeparator(true), m.navigation(page))
	}

	if page != 0 {
		items = append(items, utils.Display(fmt.Sprintf("-# Page %d/%d", page, m.PageCount())))
	}

	return utils.Components(&discord.ContainerComponent{
		AccentColor: 0x5865f2,
		Components:  items,
	})
}

func (r group) description(cmd *commands.Command, guild discord.GuildID) string {
	if cmd.Name != "translate" {
		return cmd.Description
	}

	id := r.TranslateIDs[guild]
	if !id.IsValid() {
		id = r.TranslateIDs[0]
	}

	link := "/translate"
	if id.IsValid() {
		link = fmt.Sprintf("</translate:%s>", id)
	}

	return cmd.Description + ". If you want to change the language, use " + link
}

func (r group) commandList(category helpCategory, guild discord.GuildID) string {
	width := 0
	for _, cmd := range category.commands {
		width = max(width, len(cmd.Name)+1)
	}

	rows := make([]string, len(category.commands))
	for i, cmd := range category.commands {
		padding := ""
		if i == 0 {
			padding = "\u200b"
		}

		name := fmt.Sprintf("`%s %-*s`", padding, width, cmd.Name)
		rows[i] = name + utils.EmbedSpaces(3) + r.description(cmd, guild)
	}

	return strings.Join(rows, "\n")
}

func (m HelpMenu) navigation(page int) *discord.ActionRowComponent {
	button := func(action, icon string, disabled bool) *discord.ButtonComponent {
		emoji := m.Emoji["nav_"+icon]

		return &discord.ButtonComponent{
			CustomID: discord.ComponentID("paginator:" + action),
			Style:    discord.SecondaryButtonStyle(),
			Emoji:    &discord.ComponentEmoji{ID: emoji.ID, Name: emoji.Name},
			Disabled: disabled,
		}
	}

	last := page == m.PageCount()
	return &discord.ActionRowComponent{
		button("first", "first_page", page == 0),
		button("prev", "chevron_left", page == 0),
		button("go-to-modal", "dots", m.PageCount() == 1),
		button("next", "chevron_right", last),
		button("last", "last_page", last),
	}
}
