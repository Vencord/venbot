package commands

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/config"
)

type progress struct {
	mu      sync.Mutex
	send    func(string)
	timer   *time.Timer
	visible bool
	stopped bool
	note    string
	footer  string
}

func (r *Registry) addQwen(cfg config.Config) {
	if cfg.Qwen.BaseURL == "" || cfg.Qwen.Model == "" {
		return
	}

	r.restricted(cfg.Qwen.AllowedUsers, Command{
		Name:        "qwen",
		Description: "Fry my GPU",
		Category:    "Misc",
		Usage:       "<message, image, or text file>",
		Raw:         true,
		Options:     aiOptions(),
		Cooldown:    30 * time.Second,

		Run: func(ctx context.Context, in Input) api.SendMessageData {
			messages, err := r.prepare(ctx, in, "qwen", "")
			if err != nil {
				return text(err.Error())
			}

			model := cfg.Qwen.Model

			progress := newProgress(in.Progress, model)
			defer progress.stop()

			answer, err := r.provider.Qwen(ctx, cfg, messages, progress.update)
			if err != nil {
				answer = "Qwen could not finish this response. Please try again."
			}

			return aiResponse(answer, model)
		},
	})
}

func qwenFiles(files []discord.Attachment) []discord.Attachment {
	var supported []discord.Attachment
	for _, file := range files {
		mime := attachmentType(file)
		if strings.HasPrefix(mime, "image/") || strings.HasPrefix(mime, "text/") || textMIME.MatchString(mime) {
			supported = append(supported, file)
		}
	}

	return supported
}

func newProgress(send func(string), model string) *progress {
	p := &progress{
		send:   send,
		note:   "Working on your reply...",
		footer: disclaimer(model),
	}

	p.timer = time.AfterFunc(10*time.Second, func() {
		p.mu.Lock()
		defer p.mu.Unlock()

		p.visible = true
		if !p.stopped && p.send != nil {
			p.send("*" + p.note + "*" + p.footer)
		}
	})

	return p
}

func (p *progress) update(note string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.note == note || p.stopped {
		return
	}

	p.note = note
	if p.visible && p.send != nil {
		p.send("*" + p.note + "*" + p.footer)
	}
}

func (p *progress) stop() {
	p.timer.Stop()

	p.mu.Lock()
	defer p.mu.Unlock()

	p.stopped = true
}
