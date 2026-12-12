package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/diamondburned/arikawa/v3/discord"
)

type Config struct {
	Bot Bot `toml:"bot"`

	Qwen struct {
		BaseURL      string           `toml:"base_url"`
		Model        string           `toml:"model"`
		APIKey       string           `toml:"api_key" json:"-"`
		AllowedUsers []discord.UserID `toml:"allowed_users"`
	} `toml:"qwen"`

	Gemini struct {
		Models       []string         `toml:"models"`
		APIKey       string           `toml:"api_key" json:"-"`
		AllowedUsers []discord.UserID `toml:"allowed_users"`
	} `toml:"gemini"`

	Wolfram struct {
		AppID        string           `toml:"app_id" json:"-"`
		AllowedUsers []discord.UserID `toml:"allowed_users"`
	} `toml:"wolfram"`

	Brave struct {
		APIKey string `toml:"api_key" json:"-"`
	} `toml:"brave"`

	PageProxy struct {
		URL    string `toml:"url"`
		Secret string `toml:"secret" json:"-"`
	} `toml:"page_proxy"`
}

type Bot struct {
	HomeGuildID      discord.GuildID   `toml:"home_guild_id"`
	SupportChannelID discord.ChannelID `toml:"support_channel_id"`
	Token            string            `toml:"token" json:"-"`
	Prefixes         []string          `toml:"prefixes"`
	GuildPrefixes    bool              `toml:"guild_prefixes"`
	AutoCodePreview  bool              `toml:"auto_code_preview"`
	OCR              bool              `toml:"ocr"`
}

func Load(path string) (Config, error) {
	var cfg Config

	meta, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		if readErr, ok := errors.AsType[*os.PathError](err); ok {
			return Config{}, fmt.Errorf("read configuration: %w", readErr)
		}

		if parseErr, ok := errors.AsType[toml.ParseError](err); ok {
			return Config{}, fmt.Errorf("invalid TOML configuration on line %d", parseErr.Position.Line)
		}

		return Config{}, errors.New("invalid TOML configuration, check field types")
	}

	if len(meta.Undecoded()) > 0 {
		return Config{}, errors.New("unknown configuration field, check config.example.toml")
	}

	cfg.Bot.Token = envOrDefault("VENBOTGO_TOKEN", cfg.Bot.Token)
	cfg.Brave.APIKey = envOrDefault("VENBOTGO_BRAVE_KEY", cfg.Brave.APIKey)
	cfg.PageProxy.Secret = envOrDefault("VENBOTGO_PAGE_SECRET", cfg.PageProxy.Secret)
	cfg.Qwen.APIKey = envOrDefault("VENBOTGO_QWEN_KEY", cfg.Qwen.APIKey)
	cfg.Gemini.APIKey = envOrDefault("VENBOTGO_GEMINI_KEY", cfg.Gemini.APIKey)
	cfg.Wolfram.AppID = envOrDefault("VENBOTGO_WOLFRAM_ID", cfg.Wolfram.AppID)

	for _, prefix := range cfg.Bot.Prefixes {
		if strings.TrimSpace(prefix) == "" {
			return Config{}, errors.New("bot.prefixes cannot be empty")
		}
	}

	if cfg.PageProxy.URL != "" && !validURL(cfg.PageProxy.URL, false) {
		return Config{}, errors.New("page_proxy.url must be an HTTPS URL")
	}
	if cfg.Qwen.BaseURL != "" && !validURL(cfg.Qwen.BaseURL, true) {
		return Config{}, errors.New("qwen.base_url must be an HTTP or HTTPS endpoint")
	}

	return cfg, nil
}

func envOrDefault(name, fallback string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}

	return fallback
}

func validURL(raw string, allowHTTP bool) bool {
	u, err := url.Parse(raw)

	return err == nil && u.Hostname() != "" && u.User == nil &&
		(u.Scheme == "https" || allowHTTP && u.Scheme == "http")
}
