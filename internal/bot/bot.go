package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/session"
	"github.com/diamondburned/arikawa/v3/utils/httputil"

	"venbotgo/internal/command"
	"venbotgo/internal/config"
)

type bot struct {
	stop     context.CancelFunc
	appID    discord.AppID
	ownerID  discord.UserID
	managers guildManagers
	help     helpMenus
	client   *api.Client
	registry *command.Registry
	cfg      config.Bot
	work     chan struct{}
	state    recent
	sends    [256]sync.Mutex
}

func Run(ctx context.Context, cfg config.Bot, registry *command.Registry, registerOnly bool) error {
	if cfg.Token == "" {
		return errors.New("set bot.token in the configuration or provide VENBOTGO_TOKEN")
	}

	prefixes := len(cfg.Prefixes) > 0
	guildPrefixes := prefixes && cfg.GuildPrefixes
	messages := prefixes || cfg.AutoCodePreview

	var intents gateway.Intents
	if !registerOnly {
		intents = gateway.IntentGuilds
		if messages {
			intents |= gateway.IntentDirectMessages | gateway.IntentDirectMessageReactions
		}
		if guildPrefixes || cfg.AutoCodePreview {
			intents |= gateway.IntentGuildMessages | gateway.IntentGuildMessageReactions | gateway.IntentMessageContent
		}
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()

	setup, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	s := session.NewWithIntents("Bot "+cfg.Token, intents)

	b := &bot{
		stop:     stop,
		client:   s.Client,
		cfg:      cfg,
		registry: registry,
		work:     make(chan struct{}, 16),
		state:    newRecent(),
		help:     helpMenus{active: make(map[discord.MessageID]*helpMenu)},
	}

	if !registerOnly && guildPrefixes {
		b.managers.track(s)
	}

	var guildCount int
	removeReady := s.AddSyncHandler(func(ready *gateway.ReadyEvent) {
		if ready.User.Bot {
			b.appID = ready.Application.ID
			registry.BotUser = ready.User
			guildCount = len(ready.Guilds)
		}
	})

	err := s.Open(setup)
	removeReady()
	if err != nil {
		return errors.New("could not open the gateway, check the bot token, connectivity and enabled intents")
	}
	defer s.Close()
	defer b.help.close()

	if !b.appID.IsValid() {
		return errors.New("missing bot application ID in gateway ready event")
	}

	client := s.Client.WithContext(setup)
	if !registerOnly {
		registry.Emoji, err = loadEmoji(client, b.appID)
		if err != nil {
			return err
		}
	}

	if err := b.registerCommands(client); err != nil {
		return err
	}
	if registerOnly {
		return nil
	}

	app, err := client.CurrentApplication()
	if err != nil {
		report("application owner lookup", err)
		return errors.New("could not identify the application owner")
	}

	if app.Team != nil && app.Team.OwnerID.IsValid() {
		b.ownerID = app.Team.OwnerID
	} else if app.Owner != nil {
		b.ownerID = app.Owner.ID
	}
	if !b.ownerID.IsValid() {
		return errors.New("missing application owner ID")
	}

	b.finishRestart(client)
	cancel()

	s.AddHandler(func(event *gateway.InteractionCreateEvent) {
		b.interaction(ctx, &event.InteractionEvent)
	})

	if messages {
		s.AddHandler(func(event *gateway.MessageCreateEvent) {
			b.message(ctx, &event.Message, event.Member, false)
		})

		s.AddHandler(func(event *gateway.MessageReactionAddEvent) {
			b.reaction(ctx, event)
		})
	}

	if prefixes {
		s.AddHandler(func(event *gateway.MessageUpdateEvent) {
			b.message(ctx, &event.Message, event.Member, true)
		})
	}

	fmt.Println("hi")
	fmt.Printf("Connected as %s (%s)\n", registry.BotUser.Tag(), registry.BotUser.ID)
	fmt.Printf("I am in %d guilds\n", guildCount)
	fmt.Printf("https://discord.com/oauth2/authorize?client_id=%s&permissions=8&scope=bot+applications.commands\n", registry.BotUser.ID)

	if err := s.Wait(ctx); err != nil && ctx.Err() == nil {
		return errors.New("gateway connection closed")
	}

	return nil
}

func (b *bot) registerCommands(client *api.Client) error {
	if guild := b.cfg.HomeGuildID; guild.IsValid() {
		commands, err := client.BulkOverwriteGuildCommands(b.appID, guild, b.registry.GuildRegistration())
		if err != nil {
			report("home guild registration", err)
			return errors.New("could not register home guild commands, check bot.home_guild_id and the guild installation")
		}

		b.registry.RecordCommands(guild, commands)
	}

	commands, err := client.BulkOverwriteCommands(b.appID, b.registry.Registration())
	if err != nil {
		report("global registration", err)
		return errors.New("could not register global commands")
	}

	b.registry.RecordCommands(0, commands)
	return nil
}

func report(operation string, err error) {
	if problem, ok := errors.AsType[*httputil.HTTPError](err); ok {
		log.Printf("%s failed (HTTP %d, Discord code %d)", operation, problem.Status, problem.Code)
	} else {
		log.Printf("%s failed (%T)", operation, err)
	}
}

func noMentions() *api.AllowedMentions {
	return &api.AllowedMentions{Parse: []api.AllowedMentionType{}}
}

func (b *bot) run(ctx context.Context, c *command.Command, in command.Input) (out api.SendMessageData) {
	defer func() {
		if recover() != nil {
			log.Printf("command %s failed", c.Name)
			out = api.SendMessageData{Content: "oop, that didn't go well 💥"}
		}
	}()

	timeout := 2 * time.Minute
	if c.Name == "qwen" {
		timeout = 14 * time.Minute
	}

	work, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if c.Name == "stats" {
		b.state.Lock()
		in.CachedUsers = len(b.state.users)
		b.state.Unlock()
	}

	out = c.Run(work, in)
	if work.Err() != nil {
		return api.SendMessageData{Content: "That took too long. Please try again."}
	}

	return out
}

type limitKey struct {
	user    discord.UserID
	command string
}

type seenUser struct {
	id      discord.UserID
	expires time.Time
}

type recent struct {
	sync.Mutex
	cooldowns map[limitKey]time.Time
	replies   map[discord.MessageID]reply
	users     map[string]seenUser
	nextSweep time.Time
}

func newRecent() recent {
	return recent{
		cooldowns: make(map[limitKey]time.Time),
		users:     make(map[string]seenUser),
		replies:   make(map[discord.MessageID]reply),
	}
}

const slowDown = "Slow down! 🐌"

func (b *bot) admit(c *command.Command, user discord.UserID, guild discord.GuildID, member *discord.Member) string {
	if c.OwnerOnly && user != b.ownerID || !c.Allows(user) {
		return "You don't have access to this command."
	}

	exempt := user == b.ownerID || b.managers.canManage(guild, user, member)

	state := &b.state
	state.Lock()
	defer state.Unlock()

	now := time.Now()
	if now.After(state.nextSweep) {
		for k, expiry := range state.cooldowns {
			if now.After(expiry) {
				delete(state.cooldowns, k)
			}
		}

		for id, entry := range state.replies {
			if now.After(entry.expires) {
				delete(state.replies, id)
			}
		}

		for name, user := range state.users {
			if now.After(user.expires) {
				delete(state.users, name)
			}
		}

		state.nextSweep = now.Add(30 * time.Second)
	}

	key := limitKey{user, c.Name}
	if !exempt && now.Before(state.cooldowns[key]) {
		return slowDown
	}
	if !exempt && len(state.cooldowns) >= 10000 {
		return "I'm busy. Try again shortly."
	}

	select {
	case b.work <- struct{}{}:
		if !exempt {
			state.cooldowns[key] = now.Add(c.Cooldown)
		}
		return ""
	default:
		return "I'm busy. Try again shortly."
	}
}

func (b *bot) loadChannels(ctx context.Context, in *command.Input) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	client := b.client.WithContext(ctx)
	channels, err := client.Channels(in.GuildID)
	if err != nil {
		return
	}

	for _, channel := range channels {
		in.Channels[channel.ID] = channel
	}

	// The guild channels endpoint omits threads.
	if _, ok := in.Channels[in.ChannelID]; !ok {
		if thread, err := client.Channel(in.ChannelID); err == nil {
			in.Channels[thread.ID] = *thread
		}
	}
}
