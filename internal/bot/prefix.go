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
	expires time.Time
}

func (b *bot) prefix(content string) (prefix, alias, raw string) {
	for _, p := range b.cfg.Prefixes {
		if len(content) < len(p) || !strings.EqualFold(content[:len(p)], p) {
			continue
		}
		rest := strings.TrimSpace(content[len(p):])
		split := strings.IndexFunc(rest, unicode.IsSpace)
		if split < 0 {
			return p, strings.ToLower(rest), ""
		}
		return p, strings.ToLower(rest[:split]), strings.TrimSpace(rest[split:])
	}
	return "", "", ""
}

func (b *bot) message(ctx context.Context, msg *discord.Message, member *discord.Member, edited bool) {
	if msg.Author.Bot || !msg.Author.ID.IsValid() || msg.GuildID.IsValid() && !b.cfg.GuildPrefixes {
		return
	}
	if edited && (!msg.EditedTimestamp.IsValid() || time.Since(msg.EditedTimestamp.Time()) > 5*time.Minute) {
		return
	}
	prefix, alias, raw := b.prefix(msg.Content)
	c := b.registry.Names[alias]
	if c == nil {
		return
	}
	hash := sha256.Sum256([]byte(msg.Content))
	b.state.Lock()
	previous := b.state.replies[msg.ID]
	b.state.Unlock()
	if time.Now().After(previous.expires) {
		previous = reply{}
	}
	if previous.hash == hash {
		return
	}
	if reason := b.admit(c, msg.Author.ID); reason != "" {
		if reason == "Slow down! 🐌" && !edited {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			client := b.client.WithContext(ctx)
			client.React(msg.ChannelID, msg.ID, "🛑")
			snail := b.registry.Emoji["snailcat"].APIString()
			if snail == "" {
				snail = "🐌"
			}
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
		Quote:       msg.ReferencedMessage,
		Attachments: msg.Attachments,
	}
	if user := in.Values["user"]; user != "" {
		in.Target = b.resolve(ctx, msg, in.Sender, user)
	}
	out := b.run(ctx, c, in)
	send, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	sent, err := sendReply(b.client.WithContext(send), msg, previous, out)
	if err != nil {
		report("prefix reply", err)
		return
	}
	b.state.Lock()
	defer b.state.Unlock()
	if len(b.state.replies) < 5000 || previous.id.IsValid() {
		b.state.replies[msg.ID] = reply{
			id:      sent.ID,
			user:    msg.Author.ID,
			hash:    hash,
			v2:      out.Flags&discord.IsComponentsV2 != 0,
			expires: time.Now().Add(10 * time.Minute),
		}
	}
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
		return nil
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
	out.AllowedMentions = noMentions()
	rewind := func() {
		for _, file := range out.Files {
			if reader, ok := file.Reader.(io.Seeker); ok {
				reader.Seek(0, io.SeekStart)
			}
		}
	}
	if previous.id.IsValid() {
		// V2 cannot be removed, and switching to V2 requires clearing legacy fields.
		if previous.v2 != (out.Flags&discord.IsComponentsV2 != 0) {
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
				edit.Embeds = &[]discord.Embed{}
			}
			sent, err := client.EditMessageComplex(msg.ChannelID, previous.id, edit)
			if !missing(err) {
				return sent, err
			}
			rewind()
		}
	}
	out.Reference = &discord.MessageReference{MessageID: msg.ID}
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
	if !source.IsValid() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := b.client.WithContext(ctx).DeleteMessage(event.ChannelID, event.MessageID, "")
	if err == nil || missing(err) {
		b.state.Lock()
		if b.state.replies[source].id == event.MessageID {
			delete(b.state.replies, source)
		}
		b.state.Unlock()
	}
}
