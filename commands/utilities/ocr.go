package utilities

import (
	"context"
	"os/exec"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addOCR() {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return
	}

	r.Add(commands.Command{
		Name:        "ocr",
		Description: "Extract text from an image",
		Usage:       "Attach an image or reply to one",
		Category:    category,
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

		Run: r.WithImages(r.ocr),
	})
}

func (r group) ocr(ctx context.Context, in commands.Input) api.SendMessageData {
	files := in.Attachments
	if in.Quote != nil {
		files = append(files, in.Quote.Attachments...)
	}
	if len(files) == 0 {
		return utils.Text("No attachments found.")
	}

	for _, file := range files {
		if file.ContentType != "" && !strings.HasPrefix(file.ContentType, "image/") {
			continue
		}
		if file.Size > 8<<20 {
			return utils.Text("Please use an image under 8 MiB.")
		}

		data, err := r.Provider.Download(ctx, string(file.URL), 8<<20)
		if err != nil {
			return utils.Text("Couldn't download that image.")
		}

		result, err := utils.OCR(ctx, data)
		if err != nil {
			return utils.Text("Couldn't read that image. Try a smaller PNG or JPEG.")
		}

		return utils.Text("## Extracted text\n" + utils.CodeBlock(result))
	}

	return utils.Text("Attach an image or reply to one.")
}
