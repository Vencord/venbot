package bot

import (
	"context"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/internal/command"
)

func (b *bot) interaction(ctx context.Context, e *discord.InteractionEvent) {
	if e.AppID != b.appID || !e.SenderID().IsValid() {
		return
	}

	ack, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	respond := func(kind api.InteractionResponseType, data *api.InteractionResponseData) bool {
		response := api.InteractionResponse{Type: kind, Data: data}
		if err := b.client.WithContext(ack).RespondInteraction(e.ID, e.Token, response); err != nil {
			report("interaction acknowledgement", err)
			return false
		}

		return true
	}

	reject := func(message string) {
		respond(api.MessageInteractionWithSource, &api.InteractionResponseData{
			Content:         option.NewNullableString(message),
			Flags:           discord.EphemeralMessage,
			AllowedMentions: noMentions(),
		})
	}

	switch data := e.Data.(type) {
	case *discord.AutocompleteInteraction:
		choices := api.AutocompleteStringChoices{}
		c := b.registry.Names[data.Name]
		if c != nil && c.Complete != nil && c.Allows(e.SenderID()) {
			for _, opt := range data.Options {
				if opt.Focused {
					results := c.Complete(opt.Name, opt.String())
					choices = append(choices, results[:min(25, len(results))]...)
					break
				}
			}
		}

		respond(api.AutocompleteResult, &api.InteractionResponseData{Choices: choices})

	case *discord.ButtonInteraction, *discord.StringSelectInteraction, *discord.ModalInteraction:
		if reason := b.navigate(e, respond); reason != "" {
			reject(reason)
		}

	case *discord.CommandInteraction:
		c := b.registry.Names[data.Name]
		if data.TargetID.IsValid() {
			c = b.registry.Menus[data.Name]
		}
		if c == nil {
			reject("That command is no longer available.")
			return
		}

		in := interactionInput(e, data)
		if data.Name == "OCR" && in.Quote != nil && len(in.Quote.Attachments) == 0 {
			reject("No attachments found.")
			return
		}
		if data.Name == "Translate to English" && in.Quote != nil && in.Quote.Content == "" {
			reject("The selected message has no content to translate.")
			return
		}
		if data.TargetID.IsValid() && in.Target == nil && in.Quote == nil {
			reject("Discord didn't provide the selected item.")
			return
		}

		if reason := b.admit(c, e.SenderID(), e.GuildID, e.Member); reason != "" {
			reject(reason)
			return
		}
		defer func() {
			<-b.work
		}()

		var flags discord.MessageFlags
		if c.Private || in.Values["ephemeral"] == "true" || forcedPrivate(e) {
			flags = discord.EphemeralMessage
		}

		if !respond(api.DeferredMessageInteractionWithSource, &api.InteractionResponseData{Flags: flags}) {
			return
		}

		deadline := e.ID.Time().Add(14 * time.Minute)
		ctx, stop := context.WithDeadline(ctx, deadline)
		defer stop()

		in.Progress = func(note string) {
			b.editInteraction(ctx, e, api.SendMessageData{Content: note})
		}

		out := b.run(ctx, c, in)
		sent, err := b.editInteraction(ctx, e, out)
		if err != nil {
			report("interaction edit", err)
			b.editInteraction(ctx, e, api.SendMessageData{
				Content: "I couldn't send the result. Check file permissions or try a smaller input.",
			})
			return
		}

		if menu := newHelp(c, in); menu != nil {
			b.watchHelp(sent, menu, e.Token)
		}
	}
}

func (b *bot) editInteraction(ctx context.Context, e *discord.InteractionEvent, out api.SendMessageData) (*discord.Message, error) {
	edit := api.EditInteractionResponseData{
		Flags:           out.Flags,
		AllowedMentions: noMentions(),
		Files:           out.Files,
	}

	if out.Content != "" {
		edit.Content = option.NewNullableString(out.Content)
	}
	if len(out.Components) > 0 {
		edit.Components = &out.Components
	}
	if len(out.Embeds) > 0 {
		edit.Embeds = &out.Embeds
	}

	send, done := context.WithTimeout(ctx, 20*time.Second)
	defer done()

	return b.client.WithContext(send).EditInteractionResponse(e.AppID, e.Token, edit)
}

func forcedPrivate(e *discord.InteractionEvent) bool {
	if e.Context == nil || *e.Context != discord.GuildContext {
		return false
	}

	_, guildInstall := e.AuthorizingIntegrationOwners[discord.GuildInstall]
	_, userInstall := e.AuthorizingIntegrationOwners[discord.UserInstall]
	if !userInstall || guildInstall {
		return false
	}

	if e.Member != nil && e.Member.Permissions != nil && !e.Member.Permissions.Has(discord.PermissionUseExternalApps) {
		return true
	}

	return !e.AppPermissions.Has(discord.PermissionSendMessages)
}

func interactionInput(e *discord.InteractionEvent, data *discord.CommandInteraction) command.Input {
	in := command.Input{
		Alias:   data.Name,
		Sender:  discord.GuildUser{User: *e.Sender(), Member: e.Member},
		GuildID: e.GuildID,
		Values:  make(map[string]string),
	}

	userID := data.TargetUserID()
	if msg, ok := data.Resolved.Messages[data.TargetMessageID()]; ok {
		in.Quote = &msg
	}

	for _, opt := range data.Options {
		switch opt.Type {
		case discord.UserOptionType:
			id, _ := opt.SnowflakeValue()
			userID = discord.UserID(id)
			in.Values[opt.Name] = opt.String()

		case discord.AttachmentOptionType:
			id, _ := opt.SnowflakeValue()
			if file, ok := data.Resolved.Attachments[discord.AttachmentID(id)]; ok {
				if opt.Name == "quoted-file" {
					in.QuotedFiles = append(in.QuotedFiles, file)
				} else {
					in.Attachments = append(in.Attachments, file)
				}
			}

		default:
			in.Values[opt.Name] = opt.String()
		}
	}

	if user, ok := data.Resolved.Users[userID]; ok {
		in.Target = &discord.GuildUser{User: user}
		if member, ok := data.Resolved.Members[userID]; ok {
			in.Target.Member = &member
		}
	}

	return in
}
