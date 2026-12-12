package bot

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/json/option"

	"venbotgo/internal/command"
)

type reply struct {
	id      discord.MessageID
	user    discord.UserID
	hash    [32]byte
	v2      bool
	updated time.Time
	expires time.Time
}

func (state *recent) previous(id discord.MessageID) reply {
	state.Lock()
	defer state.Unlock()

	entry := state.replies[id]
	if time.Now().After(entry.expires) {
		return reply{}
	}

	return entry
}

func (b *bot) prefix(content string) (prefix, alias, raw string) {
	for _, p := range b.cfg.Prefixes {
		if len(content) < len(p) || !strings.EqualFold(content[:len(p)], p) {
			continue
		}

		prefix = content[:len(p)]
		rest := strings.TrimSpace(content[len(p):])
		split := strings.IndexFunc(rest, unicode.IsSpace)
		if split < 0 {
			return prefix, strings.ToLower(rest), ""
		}

		return prefix, strings.ToLower(rest[:split]), strings.TrimSpace(rest[split:])
	}

	return "", "", ""
}

func (b *bot) message(ctx context.Context, msg *discord.Message, member *discord.Member, edited bool) {
	if msg.Author.Bot || !msg.Author.ID.IsValid() {
		return
	}
	if edited && (!msg.EditedTimestamp.IsValid() || time.Since(msg.EditedTimestamp.Time()) > 5*time.Minute) {
		return
	}

	prefixes := len(b.cfg.Prefixes) > 0 && (!msg.GuildID.IsValid() || b.cfg.GuildPrefixes)
	if prefixes {
		b.state.Lock()
		if len(b.state.users) < 2000 {
			b.state.users[msg.Author.Username] = seenUser{
				id:      msg.Author.ID,
				expires: time.Now().Add(10 * time.Minute),
			}
		}
		b.state.Unlock()
	}

	prefix, alias, raw := b.prefix(msg.Content)
	c := b.registry.Names[alias]
	if !prefixes || c == nil {
		if b.cfg.AutoCodePreview && !edited {
			b.autoCodePreview(ctx, msg)
		}
		return
	}

	updated := msg.Timestamp.Time()
	if edited {
		updated = msg.EditedTimestamp.Time()
	}

	hash := sha256.Sum256([]byte(msg.Content))
	previous := b.state.previous(msg.ID)
	if previous.hash == hash || updated.Before(previous.updated) {
		return
	}

	if reason := b.admit(c, msg.Author.ID, msg.GuildID, member); reason != "" {
		if reason == slowDown {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()

			client := b.client.WithContext(ctx)
			client.React(msg.ChannelID, msg.ID, "🛑")

			snail := b.registry.Emoji["snailcat"].APIString()
			client.React(msg.ChannelID, msg.ID, snail)
		}

		return
	}
	defer func() {
		<-b.work
	}()

	in := command.Input{
		Alias:       alias,
		Prefix:      prefix,
		Values:      c.PrefixValues(raw),
		Sender:      discord.GuildUser{User: msg.Author, Member: member},
		GuildID:     msg.GuildID,
		ChannelID:   msg.ChannelID,
		Quote:       msg.ReferencedMessage,
		Attachments: msg.Attachments,
	}

	if c.Name == "notsupport" && in.GuildID.IsValid() {
		in.Channels = make(map[discord.ChannelID]discord.Channel)
		b.loadChannels(ctx, &in)
	}

	if in.Quote == nil && msg.Reference != nil && msg.Reference.Type == discord.MessageReferenceTypeDefault {
		switch c.Name {
		case "ocr", "gif", "translate", "chars", "gemini", "qwen":
			lookup, cancel := context.WithTimeout(ctx, 5*time.Second)
			in.Quote, _ = b.client.WithContext(lookup).Message(msg.ChannelID, msg.Reference.MessageID)
			cancel()
		}
	}

	if user := in.Values["user"]; user != "" {
		in.Target = b.resolve(ctx, msg, in.Sender, user)
	}

	if c.Name == "gif" && msg.GuildID.IsValid() {
		if in.Values["user"] == "" && in.Quote != nil {
			in.Target = &discord.GuildUser{User: in.Quote.Author}
		}

		if in.Target != nil && in.Target.Member == nil {
			lookup, cancel := context.WithTimeout(ctx, 5*time.Second)
			in.Target.Member, _ = b.client.WithContext(lookup).Member(msg.GuildID, in.Target.ID)
			cancel()
		}
	}

	in.React = func(emoji discord.APIEmoji) {
		react, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		b.client.WithContext(react).React(msg.ChannelID, msg.ID, emoji)
	}

	sendTyping := func() {
		typing, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()

		b.client.WithContext(typing).Typing(msg.ChannelID)
	}

	if c.Name == "qwen" || c.Name == "gemini" {
		sendTyping()
	}

	source := reply{
		user:    msg.Author.ID,
		hash:    hash,
		updated: updated,
	}

	target := msg
	in.Progress = func(note string) {
		sent := b.writeReply(ctx, msg, source, api.SendMessageData{Content: note}, nil)
		if c.Name == "emoji-kitchen" && sent != nil {
			target = sent
			sendTyping()
		}
	}

	out := b.run(ctx, c, in)
	if out.Content == "" && len(out.Components) == 0 && len(out.Embeds) == 0 && len(out.Files) == 0 {
		return
	}

	sent := b.writeReply(ctx, target, source, out, newHelp(c, in))
	if c.Name == "restart" && sent != nil {
		b.restart(sent)
	}

	if c.Name == "notsupport" && out.Reference != nil && sent != nil && len(sent.Attachments) > 0 {
		cleanup, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		b.client.WithContext(cleanup).DeleteMessage(msg.ChannelID, msg.ID, "")
	}
}

func (b *bot) writeReply(
	ctx context.Context,
	msg *discord.Message,
	source reply,
	out api.SendMessageData,
	menu *helpMenu,
) *discord.Message {
	// Serialize writes for edits of the same source, without holding a lock during provider calls.
	lock := &b.sends[uint64(msg.ID>>22)%uint64(len(b.sends))]
	lock.Lock()
	defer lock.Unlock()

	previous := b.state.previous(msg.ID)
	if source.updated.Before(previous.updated) {
		return nil
	}

	send, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	sent, err := sendReply(b.client.WithContext(send), msg, previous, out)
	if err != nil && (len(out.Files) > 0 || len(out.Embeds) > 0) {
		report("prefix upload", err)
		out = api.SendMessageData{Content: "I couldn't send the result. Check file and embed permissions."}
		sent, err = sendReply(b.client.WithContext(send), msg, previous, out)
	}

	if err != nil {
		report("prefix reply", err)
		return nil
	}

	if previous.id.IsValid() && previous.id != sent.ID {
		b.help.remove(previous.id)
	}
	b.watchHelp(sent, menu, "")

	b.state.Lock()
	defer b.state.Unlock()

	if len(b.state.replies) < 5000 || previous.id.IsValid() {
		source.id = sent.ID
		source.v2 = out.Flags&discord.IsComponentsV2 != 0
		source.expires = time.Now().Add(10 * time.Minute)
		b.state.replies[msg.ID] = source
	}

	return sent
}

var userNumber = regexp.MustCompile(`[0-9]{17,20}`)

func (b *bot) resolve(ctx context.Context, msg *discord.Message, sender discord.GuildUser, value string) *discord.GuildUser {
	id, _ := discord.ParseSnowflake(userNumber.FindString(value))
	matches := func(user discord.User) bool {
		return user.ID == discord.UserID(id) || user.Username == value
	}

	if matches(sender.User) {
		return &sender
	}

	for _, mention := range msg.Mentions {
		if matches(mention.User) {
			return &mention
		}
	}

	if quoted := msg.ReferencedMessage; quoted != nil && matches(quoted.Author) {
		return &discord.GuildUser{User: quoted.Author}
	}

	if !id.IsValid() {
		b.state.Lock()
		user := b.state.users[value]
		b.state.Unlock()

		if time.Now().After(user.expires) {
			return nil
		}

		id = discord.Snowflake(user.id)
	}

	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	client := b.client.WithContext(ctx)
	if msg.GuildID.IsValid() {
		if member, err := client.Member(msg.GuildID, discord.UserID(id)); err == nil {
			return &discord.GuildUser{User: member.User, Member: member}
		}
	}

	user, err := client.User(discord.UserID(id))
	if err != nil {
		return nil
	}

	return &discord.GuildUser{User: *user}
}

func missing(err error) bool {
	problem, ok := errors.AsType[*httputil.HTTPError](err)
	return ok && problem.Status == 404
}

func sendReply(client *api.Client, msg *discord.Message, previous reply, out api.SendMessageData) (*discord.Message, error) {
	if out.AllowedMentions == nil {
		out.AllowedMentions = noMentions()
	}

	rewind := func() {
		for _, file := range out.Files {
			if reader, ok := file.Reader.(io.Seeker); ok {
				reader.Seek(0, io.SeekStart)
			}
		}
	}

	if previous.id.IsValid() {
		// Discord cannot remove the V2 flag once set.
		if previous.v2 && out.Flags&discord.IsComponentsV2 == 0 {
			err := client.DeleteMessage(msg.ChannelID, previous.id, "")
			if err != nil && !missing(err) {
				return nil, err
			}
		} else {
			edit := api.EditMessageData{
				Content:         option.NewNullableString(out.Content),
				Embeds:          new(append([]discord.Embed{}, out.Embeds...)),
				Components:      new(append(discord.TopLevelComponents{}, out.Components...)),
				AllowedMentions: out.AllowedMentions,
				Attachments:     &[]discord.Attachment{},
				Files:           out.Files,
				Flags:           &out.Flags,
			}
			if out.Flags&discord.IsComponentsV2 != 0 {
				edit.Content = option.NullString
			}

			sent, err := client.EditMessageComplex(msg.ChannelID, previous.id, edit)
			if !missing(err) {
				return sent, err
			}

			rewind()
		}
	}

	if out.Reference == nil {
		out.Reference = &discord.MessageReference{MessageID: msg.ID}
	}
	sent, err := client.SendMessageComplex(msg.ChannelID, out)
	if missing(err) {
		rewind()
		out.Reference = nil
		return client.SendMessageComplex(msg.ChannelID, out)
	}

	return sent, err
}

func (b *bot) reaction(ctx context.Context, event *gateway.MessageReactionAddEvent) {
	switch strings.TrimSuffix(event.Emoji.Name, "\ufe0f") {
	case "❌", "🗑":
	default:
		return
	}

	b.state.Lock()
	var source discord.MessageID
	for id, entry := range b.state.replies {
		if entry.id == event.MessageID && entry.user == event.UserID && time.Now().Before(entry.expires) {
			source = id
			break
		}
	}
	b.state.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	client := b.client.WithContext(ctx)
	if !source.IsValid() {
		if event.MessageAuthorID != b.registry.BotUser.ID {
			return
		}

		msg, err := client.Message(event.ChannelID, event.MessageID)
		if err != nil || msg.Author.ID != b.registry.BotUser.ID || msg.ReferencedMessage == nil {
			return
		}
		if msg.ReferencedMessage.Author.ID != event.UserID {
			return
		}

		source = msg.ReferencedMessage.ID
	}

	err := client.DeleteMessage(event.ChannelID, event.MessageID, "")
	if err == nil || missing(err) {
		b.help.remove(event.MessageID)

		b.state.Lock()
		if b.state.replies[source].id == event.MessageID {
			delete(b.state.replies, source)
		}
		b.state.Unlock()
	}
}
