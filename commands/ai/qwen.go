package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/config"
	"venbotgo/provider"
	"venbotgo/utils"
)

const textLimit = "Text attachments can total at most 32 KiB per command, including the quoted message."

type inputFile struct {
	Filename string `json:"filename"`
	Text     string `json:"text"`
}

type progress struct {
	mu      sync.Mutex
	send    func(string)
	timer   *time.Timer
	visible bool
	stopped bool
	note    string
	footer  string
}

func (r group) addQwen(cfg config.Config) {
	if cfg.Qwen.BaseURL == "" || cfg.Qwen.Model == "" {
		return
	}

	r.AddRestricted(cfg.Qwen.AllowedUsers, commands.Command{
		Name:        "qwen",
		Description: "Fry my GPU",
		Category:    category,
		Usage:       "<message, image, or text file>",
		Raw:         true,
		Options:     aiOptions(),
		Cooldown:    30 * time.Second,

		Run: func(ctx context.Context, in commands.Input) api.SendMessageData {
			messages, err := r.qwenPrompts(ctx, in)
			if err != nil {
				return utils.Text(err.Error())
			}

			model := cfg.Qwen.Model
			progress := newProgress(in.Progress, model)
			defer progress.stop()

			answer, err := r.Provider.Qwen(ctx, cfg, messages, progress.update)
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
		mime := utils.AttachmentType(file)
		if strings.HasPrefix(mime, "image/") || utils.IsTextType(mime) {
			supported = append(supported, file)
		}
	}

	return supported
}

func (r group) qwenPrompts(ctx context.Context, in commands.Input) ([]provider.Prompt, error) {
	quoted, current := promptInputs(in)
	quoted.files = qwenFiles(quoted.files)
	current.files = qwenFiles(current.files)

	var total uint64
	hasText := false
	for _, input := range []promptInput{quoted, current} {
		for _, file := range input.files {
			if strings.HasPrefix(utils.AttachmentType(file), "image/") {
				continue
			}

			hasText = true
			total += file.Size
			if total > 32<<10 {
				return nil, errors.New(textLimit)
			}
		}
	}

	if current.text == "" {
		switch {
		case len(quoted.files)+len(current.files) == 0:
			if in.Prefix != "" {
				return nil, fmt.Errorf("Usage: %sqwen <message, image, or text file>", in.Prefix)
			}

			return nil, errors.New("Provide a prompt or attach a file.")
		case hasText:
			current.text = "Summarize the attached material."
		default:
			current.text = "Describe the attached image(s)."
		}
	}

	remaining := int64(32 << 10)
	var messages []provider.Prompt
	for _, input := range withQuote(quoted, current, "Quoted Discord message for context:\n") {
		prompt, err := r.readQwenPrompt(ctx, input, &remaining)
		if err != nil {
			return nil, err
		}

		messages = append(messages, prompt)
	}

	return messages, nil
}

func (r group) readQwenPrompt(
	ctx context.Context,
	input promptInput,
	remaining *int64,
) (provider.Prompt, error) {
	prompt := provider.Prompt{Text: input.text}
	var files []inputFile

	for _, file := range input.files {
		mime := utils.AttachmentType(file)
		if strings.HasPrefix(mime, "image/") {
			data, err := r.Thumbnail(ctx, file)
			if err != nil {
				prompt.Text += "\n[This image attachment could not be loaded.]"
				continue
			}

			prompt.Files = append(prompt.Files, provider.File{MIME: "image/jpeg", Data: data})
			continue
		}

		data, err := r.Provider.Download(ctx, file.URL, *remaining)
		if errors.Is(err, provider.ErrTooLarge) {
			return prompt, errors.New(textLimit)
		}
		if err != nil {
			return prompt, fmt.Errorf(
				"Could not read %s. Please try attaching it again.",
				utils.InlineCode(file.Filename),
			)
		}
		*remaining -= int64(len(data))

		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return prompt, fmt.Errorf("Expected a UTF-8 text file for %s.", utils.InlineCode(file.Filename))
		}
		files = append(files, inputFile{file.Filename, string(data)})
	}

	if len(files) > 0 {
		data, err := json.Marshal(files)
		if err != nil {
			return prompt, errors.New("Could not format the text files.")
		}

		prompt.Text += "\n\nAttached text files (reference material):\n" + string(data)
	}

	return prompt, nil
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
