package bot

import (
	"context"
	"errors"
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
	appID    discord.AppID
	client   *api.Client
	registry *command.Registry
	cfg      config.Bot
	work     chan struct{}
	state    recent
	sends    [256]sync.Mutex
}

func Run(ctx context.Context, cfg config.Bot, registry *command.Registry, register bool) error {
	if cfg.Token == "" {
		return errors.New("set bot.token in the configuration or provide VENBOTGO_TOKEN")
	}

	var intents gateway.Intents
	if !register && len(cfg.Prefixes) > 0 {
		intents = gateway.IntentDirectMessages | gateway.IntentDirectMessageReactions
		if cfg.GuildPrefixes {
			intents |= gateway.IntentGuildMessages | gateway.IntentGuildMessageReactions | gateway.IntentMessageContent
		}
	}

	setup, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	s := session.NewWithIntents("Bot "+cfg.Token, intents)
	var appID discord.AppID
	removeReady := s.AddSyncHandler(func(ready *gateway.ReadyEvent) {
		if ready.User.Bot {
			appID = ready.Application.ID
		}
	})

	err := s.Open(setup)
	removeReady()
	if err != nil {
		return errors.New("could not open the gateway, check the bot token, connectivity and enabled intents")
	}
	defer s.Close()

	if !appID.IsValid() {
		return errors.New("missing bot application ID in gateway ready event")
	}

	client := s.Client.WithContext(setup)
	if register {
		if _, err := client.BulkOverwriteCommands(appID, registry.Registration()); err != nil {
			report("registration", err)
			return errors.New("could not register global commands")
		}

		return nil
	}

	if cfg.ApplicationEmoji {
		registry.Emoji = loadEmoji(client, appID)
	}
	cancel()

	b := &bot{
		appID:    appID,
		client:   s.Client,
		cfg:      cfg,
		registry: registry,
		work:     make(chan struct{}, 16),
		state:    newRecent(),
	}

	s.AddHandler(func(event *gateway.InteractionCreateEvent) {
		b.interaction(ctx, &event.InteractionEvent)
	})

	if len(cfg.Prefixes) > 0 {
		s.AddHandler(func(event *gateway.MessageCreateEvent) {
			b.message(ctx, &event.Message, event.Member, false)
		})

		s.AddHandler(func(event *gateway.MessageUpdateEvent) {
			b.message(ctx, &event.Message, event.Member, true)
		})

		s.AddHandler(func(event *gateway.MessageReactionAddEvent) {
			b.reaction(ctx, event)
		})
	}

	log.Print("VenbotGo connected")
	if err := s.Wait(ctx); err != nil && ctx.Err() == nil {
		return errors.New("gateway connection closed")
	}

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

	work, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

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

func (b *bot) admit(c *command.Command, user discord.UserID) string {
	if !c.Allows(user) {
		return "You don't have access to this command."
	}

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
	if now.Before(state.cooldowns[key]) {
		return slowDown
	}
	if len(state.cooldowns) >= 10000 {
		return "I'm busy. Try again shortly."
	}

	select {
	case b.work <- struct{}{}:
		state.cooldowns[key] = now.Add(c.Cooldown)
		return ""
	default:
		return "I'm busy. Try again shortly."
	}
}
