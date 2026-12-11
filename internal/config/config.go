package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

type Config struct {
	ApplicationID    discord.AppID               `json:"application_id"`
	Prefixes         []string                    `json:"prefixes"`
	GuildPrefixes    bool                        `json:"guild_prefixes"`
	SourceURL        string                      `json:"source_url"`
	ApplicationEmoji bool                        `json:"application_emoji"`
	OCR              bool                        `json:"ocr"`
	PageProxy        string                      `json:"page_proxy"`
	BraveKey         string                      `json:"-"`
	PageSecret       string                      `json:"-"`
	QwenURL          string                      `json:"qwen_url"`
	QwenModel        string                      `json:"qwen_model"`
	GeminiModels     []string                    `json:"gemini_models"`
	Access           map[string][]discord.UserID `json:"access"`
	Token            string                      `json:"-"`
	QwenKey          string                      `json:"-"`
	GeminiKey        string                      `json:"-"`
	WolframID        string                      `json:"-"`
	TenorKey         string                      `json:"-"`
	TranslateKey     string                      `json:"-"`
}

func Load(path string) (Config, error) {
	var cfg Config

	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read configuration: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if !json.Valid(raw) || decoder.Decode(&cfg) != nil {
		return cfg, errors.New("invalid configuration, check field names and use quoted Discord IDs")
	}

	cfg.Token = os.Getenv("VENBOTGO_TOKEN")
	cfg.BraveKey = os.Getenv("VENBOTGO_BRAVE_KEY")
	cfg.PageSecret = os.Getenv("VENBOTGO_PAGE_SECRET")
	cfg.QwenKey = os.Getenv("VENBOTGO_QWEN_KEY")
	cfg.GeminiKey = os.Getenv("VENBOTGO_GEMINI_KEY")
	cfg.WolframID = os.Getenv("VENBOTGO_WOLFRAM_ID")
	cfg.TenorKey = os.Getenv("VENBOTGO_TENOR_KEY")
	cfg.TranslateKey = os.Getenv("VENBOTGO_TRANSLATE_KEY")

	if !cfg.ApplicationID.IsValid() {
		return cfg, errors.New("set application_id to the new Discord application's ID")
	}

	for _, prefix := range cfg.Prefixes {
		if strings.TrimSpace(prefix) == "" {
			return cfg, errors.New("prefixes cannot be empty")
		}
	}

	if cfg.SourceURL != "" && !validURL(cfg.SourceURL, false) {
		return cfg, errors.New("source_url must be an HTTPS URL")
	}
	if cfg.PageProxy != "" && !validURL(cfg.PageProxy, false) {
		return cfg, errors.New("page_proxy must be an HTTPS URL")
	}
	if cfg.QwenURL != "" && !validURL(cfg.QwenURL, true) {
		return cfg, errors.New("qwen_url must be an HTTP or HTTPS endpoint")
	}

	return cfg, nil
}

func validURL(raw string, allowHTTP bool) bool {
	u, err := url.Parse(raw)

	return err == nil && u.Hostname() != "" && u.User == nil &&
		(u.Scheme == "https" || allowHTTP && u.Scheme == "http")
}
