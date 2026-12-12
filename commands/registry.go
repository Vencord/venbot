package commands

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/config"
	"venbotgo/provider"
)

type Input struct {
	CachedUsers int
	React       func(discord.APIEmoji)
	Progress    func(string)
	Alias       string
	Prefix      string
	Values      map[string]string
	Sender      discord.GuildUser
	GuildID     discord.GuildID
	ChannelID   discord.ChannelID
	Channels    map[discord.ChannelID]discord.Channel
	Target      *discord.GuildUser
	Quote       *discord.Message
	Attachments []discord.Attachment
	QuotedFiles []discord.Attachment
}

type Handler func(context.Context, Input) api.SendMessageData

type Command struct {
	Name        string
	Aliases     []string
	Category    string
	Description string
	Usage       string
	Options     discord.CommandOptions
	Menu        string
	MenuType    discord.CommandType
	GuildOnly   bool
	OwnerOnly   bool
	Private     bool
	Raw         bool
	Cooldown    time.Duration
	Users       []discord.UserID

	ParsePrefix func(string) map[string]string
	Complete    func(field, query string) []discord.StringChoice
	Run         Handler
}

type Registry struct {
	BotUser      discord.User
	translateIDs map[discord.GuildID]discord.CommandID
	images       chan struct{}
	Emoji        map[string]discord.Emoji
	provider     *provider.Client
	Commands     []*Command
	Names        map[string]*Command
	Menus        map[string]*Command
	prefixes     []string
	categories   []string
	started      time.Time
}

func (in Input) Invocation() string {
	if in.Prefix == "" {
		return "/" + in.Alias
	}

	return in.Prefix + in.Alias
}

func (c *Command) Allows(id discord.UserID) bool {
	return c.Users == nil || slices.Contains(c.Users, id)
}

func (c *Command) PrefixValues(raw string) map[string]string {
	if c.ParsePrefix != nil {
		return c.ParsePrefix(raw)
	}

	values := make(map[string]string)
	if c.Raw {
		values[c.Options[0].Name()] = raw
		return values
	}

	for i, arg := range strings.Fields(raw) {
		if i >= len(c.Options) {
			break
		}
		values[c.Options[i].Name()] = arg
	}

	return values
}

// Prefix arguments used JavaScript Number, including decimal leading zeros and explicit bases.
func number(raw string) float64 {
	if strings.ContainsRune(raw, '_') {
		return math.NaN()
	}

	if len(raw) > 2 && raw[0] == '0' && strings.ContainsRune("xXoObB", rune(raw[1])) {
		n, err := strconv.ParseUint(raw, 0, 64)
		if err != nil {
			return math.NaN()
		}

		return float64(n)
	}

	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsInf(n, 0) {
		return math.NaN()
	}

	return n
}

func New(cfg config.Config) *Registry {
	r := &Registry{
		translateIDs: make(map[discord.GuildID]discord.CommandID),
		images:       make(chan struct{}, 2),
		provider:     provider.New(),
		Names:        make(map[string]*Command),
		Menus:        make(map[string]*Command),
		prefixes:     cfg.Bot.Prefixes,
		started:      time.Now(),
	}

	r.addRestart()
	r.addSay()

	r.addCoinflip()
	r.addRoll()

	r.addDiscordStatus()
	r.addHelp()
	r.addIntl()
	r.addSource()
	r.addStats()

	r.addAnti()
	r.addBlobcatCozy()
	r.addChars()
	r.addCodePreview()
	r.addEmojiKitchen()
	r.addGemini(cfg)
	r.addGIF()
	r.addHowGay()
	r.addMinky()
	r.addQwen(cfg)
	r.addTranslate()
	r.addWolfram(cfg)

	r.addNotSupport(cfg.Bot.SupportChannelID)

	if cfg.Bot.OCR {
		r.addOCR()
	}

	slices.SortFunc(r.Commands, func(a, b *Command) int {
		return cmp.Or(cmp.Compare(a.Category, b.Category), cmp.Compare(a.Name, b.Name))
	})

	for _, c := range r.Commands {
		if !slices.Contains(r.categories, c.Category) {
			r.categories = append(r.categories, c.Category)
		}
	}

	return r
}

func (r *Registry) add(c Command) {
	if c.Cooldown == 0 {
		c.Cooldown = 10 * time.Second
	}

	r.Commands = append(r.Commands, &c)

	for _, key := range append([]string{c.Name}, c.Aliases...) {
		if r.Names[key] != nil {
			panic("duplicate command: " + key)
		}
		r.Names[key] = &c
	}

	if c.Menu != "" {
		r.Menus[c.Menu] = &c
	}
}

func (r *Registry) restricted(users []discord.UserID, c Command) {
	if len(users) > 0 {
		c.Users = users
		r.add(c)
	}
}

func (r *Registry) GuildRegistration() []api.CreateCommandData {
	var commands []api.CreateCommandData
	for _, c := range r.Commands {
		data := api.CreateCommandData{
			Name:        c.Name,
			Description: c.Description,
			Type:        discord.ChatInputCommand,
			Options:     c.Options,
		}
		if c.OwnerOnly {
			data.DefaultMemberPermissions = new(discord.Permissions)
		}

		commands = append(commands, data)

		if c.Menu != "" {
			data.Name = c.Menu
			data.Type = c.MenuType
			data.Description = ""
			data.Options = nil
			commands = append(commands, data)
		}
	}

	return commands
}

func (r *Registry) Registration() []api.CreateCommandData {
	commands := r.GuildRegistration()
	for i := range commands {
		commands[i].IntegrationTypes = []discord.IntegrationType{discord.GuildInstall, discord.UserInstall}
		commands[i].Contexts = []discord.InteractionContext{discord.GuildContext}
		c := r.Names[commands[i].Name]
		if c == nil || !c.GuildOnly {
			commands[i].Contexts = append(commands[i].Contexts, discord.BotDMContext, discord.PrivateChannelContext)
		}
	}

	return commands
}

func (r *Registry) RecordCommands(guild discord.GuildID, commands []discord.Command) {
	for _, cmd := range commands {
		if cmd.Name == "translate" {
			r.translateIDs[guild] = cmd.ID
			return
		}
	}
}

func stringOption(name, description string, required bool) *discord.StringOption {
	return &discord.StringOption{
		OptionName:  name,
		Description: description,
		Required:    required,
	}
}

func userOption(required bool) *discord.UserOption {
	return &discord.UserOption{
		OptionName:  "user",
		Description: "Whose avatar or profile to use",
		Required:    required,
	}
}
