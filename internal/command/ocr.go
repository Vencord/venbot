package command

import (
	"context"
	"os/exec"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/internal/media"
)

func (r *Registry) addOCR() {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return
	}
	r.add(Command{
		Name:        "ocr",
		Description: "Extract text from an image",
		Usage:       "Attach an image or reply to one",
		Category:    "Utilities",
		Private:     true,
		Menu:        "OCR",
		MenuType:    discord.MessageCommand,
		Options: discord.CommandOptions{
			&discord.AttachmentOption{
				OptionName:  "image",
				Description: "Image containing text",
				Required:    true,
			},
		},
		Run: r.withImages(r.ocr),
	})
}

func (r *Registry) ocr(ctx context.Context, in Input) api.SendMessageData {
	files := in.Attachments
	if in.Quote != nil {
		files = append(files, in.Quote.Attachments...)
	}
	if len(files) == 0 {
		return text("No attachments found.")
	}
	for _, file := range files {
		if file.ContentType != "" && !strings.HasPrefix(file.ContentType, "image/") {
			continue
		}
		if file.Size > 8<<20 {
			return text("Please use an image under 8 MiB.")
		}
		data, err := r.provider.Download(ctx, string(file.URL), 8<<20)
		if err != nil {
			return text("Couldn't download that image.")
		}
		result, err := media.OCR(ctx, data)
		if err != nil {
			return text("Couldn't read that image. Try a smaller PNG or JPEG.")
		}
		if result == "" {
			return text("No text found.")
		}
		return text("## Extracted text\n" + codeblock(result))
	}
	return text("Attach an image or reply to one.")
}

func (r *Registry) withImages(run func(context.Context, Input) api.SendMessageData) func(context.Context, Input) api.SendMessageData {
	return func(ctx context.Context, in Input) api.SendMessageData {
		select {
		case r.images <- struct{}{}:
			defer func() {
				<-r.images
			}()
			return run(ctx, in)
		case <-ctx.Done():
			return text("Image processing timed out.")
		}
	}
}
