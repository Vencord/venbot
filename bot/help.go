package bot

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/commands"
	"venbotgo/commands/info"
	"venbotgo/utils"
)

type helpMenus struct {
	mu     sync.Mutex
	active map[discord.MessageID]*helpMenu
}

type helpMenu struct {
	owner      discord.UserID
	guild      discord.GuildID
	invocation string
	page       int
	timer      *time.Timer
}

func newHelp(c *commands.Command, in commands.Input) *helpMenu {
	if c.Name != "help" || in.Values["command"] != "" {
		return nil
	}

	return &helpMenu{
		owner:      in.Sender.ID,
		guild:      in.GuildID,
		invocation: in.Invocation(),
	}
}

func (h *helpMenus) close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, menu := range h.active {
		menu.timer.Stop()
	}

	clear(h.active)
}

func (h *helpMenus) remove(id discord.MessageID) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.stopLocked(id)
}

func (h *helpMenus) stopLocked(id discord.MessageID) {
	if menu := h.active[id]; menu != nil {
		menu.timer.Stop()
		delete(h.active, id)
	}
}

func (b *bot) watchHelp(msg *discord.Message, menu *helpMenu, token string) {
	id, channel := msg.ID, msg.ChannelID
	h := &b.help
	h.mu.Lock()
	defer h.mu.Unlock()

	h.stopLocked(id)
	if menu == nil || len(h.active) >= 5000 {
		return
	}

	h.active[id] = menu
	menu.timer = time.AfterFunc(5*time.Minute, func() {
		h.mu.Lock()
		if h.active[id] != menu {
			h.mu.Unlock()
			return
		}

		delete(h.active, id)
		h.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		help := info.NewHelpMenu(b.registry, menu.owner == b.ownerID)
		out := help.Page(menu.guild, menu.invocation, menu.page, true)
		client := b.client.WithContext(ctx)
		if token != "" {
			client.EditInteractionResponse(b.appID, token, api.EditInteractionResponseData{
				Components: &out.Components,
			})
		} else {
			client.EditMessageComplex(channel, id, api.EditMessageData{
				Components: &out.Components,
			})
		}
	})
}

func (b *bot) navigate(
	e *discord.InteractionEvent,
	respond func(api.InteractionResponseType, *api.InteractionResponseData) bool,
) string {
	const expired = "This menu has expired. Use /help to reopen it."
	if e.Message == nil {
		return expired
	}

	b.help.mu.Lock()
	menu := b.help.active[e.Message.ID]
	b.help.mu.Unlock()

	if menu == nil {
		return expired
	}
	if menu.owner != e.SenderID() {
		if _, modal := e.Data.(*discord.ModalInteraction); modal {
			return "This modal is not for you! 💢"
		}

		return "This button is not for you! 💢"
	}

	help := info.NewHelpMenu(b.registry, menu.owner == b.ownerID)
	total := help.PageCount()
	page := menu.page
	switch data := e.Data.(type) {
	case *discord.ButtonInteraction:
		switch data.CustomID {
		case "paginator:first":
			page = 0
		case "paginator:prev":
			page = max(0, page-1)
		case "paginator:next":
			page = min(total, page+1)
		case "paginator:last":
			page = total
		case "paginator:go-to-modal":
			respond(api.ModalResponse, pageModal())
			return ""
		default:
			return "Unknown button."
		}

	case *discord.StringSelectInteraction:
		if data.CustomID != "paginator:go-to" || len(data.Values) != 1 {
			return "Choose a category."
		}

		category, err := strconv.Atoi(data.Values[0])
		if err != nil || category < 0 || category >= total {
			return "Choose a category."
		}

		page = category + 1

	case *discord.ModalInteraction:
		field, ok := data.Components.Find("page").(*discord.TextInputComponent)
		if data.CustomID != "paginator:go-to-modal-submit" || !ok {
			return "Enter a page number."
		}

		page, _ = strconv.Atoi(field.Value)
		if page < 1 || page > total {
			return fmt.Sprintf("Invalid page number. Must be a valid number and between 1 and %d", total)
		}
	}

	out := help.Page(menu.guild, menu.invocation, page, false)
	updated := respond(api.UpdateMessage, &api.InteractionResponseData{
		Components:      &out.Components,
		Flags:           out.Flags,
		AllowedMentions: utils.NoMentions(),
	})
	if updated {
		b.watchHelp(e.Message, &helpMenu{
			owner:      menu.owner,
			guild:      menu.guild,
			invocation: menu.invocation,
			page:       page,
		}, e.Token)
	}

	return ""
}

func pageModal() *api.InteractionResponseData {
	return &api.InteractionResponseData{
		Title:    option.NewNullableString("Go To Page"),
		CustomID: option.NewNullableString("paginator:go-to-modal-submit"),
		Components: &discord.TopLevelComponents{
			&discord.ActionRowComponent{
				&discord.TextInputComponent{
					CustomID:     "page",
					Label:        "Page Number",
					Placeholder:  "1",
					Style:        discord.TextInputShortStyle,
					Required:     true,
					LengthLimits: [2]int{1, 4},
				},
			},
		},
	}
}
