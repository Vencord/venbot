package commands

import (
	"context"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/config"
)

func (r *Registry) addGemini(cfg config.Config) {
	if cfg.Gemini.APIKey == "" || len(cfg.Gemini.Models) == 0 {
		return
	}

	r.restricted(cfg.Gemini.AllowedUsers, Command{
		Name:        "gemini",
		Aliases:     []string{"gem", "ai", "gen", "genai", "gemma"},
		Description: "Chat with Gemini AI",
		Category:    "Misc",
		Usage:       "<message>",
		Raw:         true,

		Options: append(aiOptions(), &discord.BooleanOption{
			OptionName:  "gemma",
			Description: "Use Gemma instead",
		}),

		Cooldown: 30 * time.Second,

		Run: func(ctx context.Context, in Input) api.SendMessageData {
			messages, err := r.prepare(ctx, in, "gemini", cfg.Gemini.APIKey)
			if err != nil {
				return text(err.Error())
			}

			models := cfg.Gemini.Models
			if in.Alias == "gemma" || in.Values["gemma"] == "true" {
				models = append([]string{"gemma-4-31b-it"}, models...)
			}

			answer, model, err := r.provider.Gemini(ctx, cfg, models, messages)
			if err != nil {
				return text("oop, that didn't go well 💥")
			}
			if model == "" {
				return text(answer)
			}

			return aiResponse(answer, model)
		},
	})
}
