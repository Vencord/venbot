package bot

import (
	"context"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/commands"
	"venbotgo/utils"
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
		respond(api.MessageInteractionWithSource, privateResponse(message))
	}

	switch data := e.Data.(type) {
	case *discord.AutocompleteInteraction:
		choices := api.AutocompleteStringChoices{}
		c := b.registry.Names[data.Name]
		if c != nil && c.Complete != nil && c.Allows(e.SenderID()) {
			for _, opt := range data.Options {
				if opt.Focused {
					isOwner := e.SenderID() == b.ownerID
					results := c.Complete(opt.Name, opt.String(), isOwner)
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

		if c.Name == "say" {
			out := b.run(ack, c, in)
			respond(api.MessageInteractionWithSource, b.sayResponse(ack, e, out, flags))
			return
		}

		if !respond(api.DeferredMessageInteractionWithSource, &api.InteractionResponseData{Flags: flags}) {
			return
		}

		deadline := e.ID.Time().Add(14 * time.Minute)
		ctx, stop := context.WithDeadline(ctx, deadline)
		defer stop()

		if c.Name == "notsupport" {
			in.Channels = data.Resolved.Channels
			if in.Channels == nil {
				in.Channels = make(map[discord.ChannelID]discord.Channel)
			}
			if e.Channel != nil {
				in.Channels[e.ChannelID] = *e.Channel
			}

			if _, installed := e.AuthorizingIntegrationOwners[discord.GuildInstall]; installed {
				b.loadChannels(ctx, &in)
			}
		}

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

		if c.Name == "restart" {
			b.restart(sent)
		}

		if menu := newHelp(c, in); menu != nil {
			b.watchHelp(sent, menu, e.Token)
		}
	}
}

func privateResponse(content string) *api.InteractionResponseData {
	return &api.InteractionResponseData{
		Content:         option.NewNullableString(content),
		Flags:           discord.EphemeralMessage,
		AllowedMentions: utils.NoMentions(),
	}
}

func (b *bot) sayResponse(
	ctx context.Context,
	e *discord.InteractionEvent,
	out api.SendMessageData,
	flags discord.MessageFlags,
) *api.InteractionResponseData {
	if out.AllowedMentions == nil {
		return privateResponse(out.Content)
	}

	_, guildInstall := e.AuthorizingIntegrationOwners[discord.GuildInstall]
	if guildInstall || e.Context == nil || *e.Context == discord.BotDMContext {
		send, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
		defer cancel()

		_, err := b.client.WithContext(send).SendMessageComplex(e.ChannelID, out)
		if err == nil {
			return privateResponse("done")
		}

		// A timeout can mean the message was sent but the response was lost.
		if send.Err() != nil {
			return privateResponse("Couldn't confirm delivery. Check the channel before trying again.")
		}
	}

	return &api.InteractionResponseData{
		Content:         option.NewNullableString(out.Content),
		AllowedMentions: out.AllowedMentions,
		Flags:           flags,
	}
}

func (b *bot) editInteraction(
	ctx context.Context,
	e *discord.InteractionEvent,
	out api.SendMessageData,
) (*discord.Message, error) {
	edit := api.EditInteractionResponseData{
		Flags:           out.Flags,
		AllowedMentions: utils.NoMentions(),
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

func interactionInput(e *discord.InteractionEvent, data *discord.CommandInteraction) commands.Input {
	in := commands.Input{
		Alias:     data.Name,
		Sender:    discord.GuildUser{User: *e.Sender(), Member: e.Member},
		GuildID:   e.GuildID,
		ChannelID: e.ChannelID,
		Values:    make(map[string]string),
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
