package utilities

import (
	"context"
	"errors"
	"path"
	"regexp"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/provider"
	"venbotgo/utils"
)

var (
	previewTooLong = errors.New("That preview is too long. Try fewer lines or links.")
	codeLanguage   = regexp.MustCompile(`^\w+$`)
)

func (r group) addCodePreview() {
	r.Add(commands.Command{
		Name:        "codepreview",
		Category:    category,
		Description: "Preview lines or send whole files from GitHub, GitLab, Gitea or Forgejo",
		Usage:       "<link> [link] [link]",
		Raw:         true,

		Options: discord.CommandOptions{
			commands.StringOption("links", "Up to three file links. Add #L5 or #L5-L10 to preview specific lines", true),
		},

		Run: r.manualCodePreview,
	})
}

func (r group) manualCodePreview(ctx context.Context, in commands.Input) api.SendMessageData {
	files := r.Provider.CodeLines(ctx, in.Values["links"], true)
	if len(files) == 0 {
		return utils.Text("Couldn't preview any files. Use public file links, optionally ending in #L5 or #L5-L10.")
	}

	var out api.SendMessageData
	for _, result := range files {
		if result.WholeFile == nil {
			continue
		}

		name := path.Base(result.Path)
		if result.Spoiler {
			name = api.AttachmentSpoilerPrefix + name
		}

		out.Files = append(out.Files, utils.Attachment(name, result.WholeFile))
	}

	content, err := formatSnippets(files)
	if err != nil {
		content = err.Error()
	}

	out.Content = content
	return out
}

func CodePreview(ctx context.Context, client *provider.Client, links string) (string, error) {
	return formatSnippets(client.CodeLines(ctx, links, false))
}

func formatSnippets(files []provider.CodeSnippet) (string, error) {
	var preview strings.Builder
	for _, file := range files {
		if preview.Len() > 0 {
			preview.WriteString("\n\n")
		}

		file.Content = utils.StripIndent(file.Content)
		if utils.UTF16Len(file.Content) > 2000 {
			return "", previewTooLong
		}

		preview.WriteString(formatSnippet(file))
	}

	if utils.UTF16Len(preview.String()) > 2000 {
		return "", previewTooLong
	}

	return preview.String(), nil
}

func formatSnippet(file provider.CodeSnippet) string {
	snippet := "**" + utils.MaskedLink(file.Path, file.SourceURL) + "**"

	if file.WholeFile == nil {
		name := path.Base(file.Path)
		language := name[strings.LastIndexByte(name, '.')+1:]
		if !codeLanguage.MatchString(language) {
			language = ""
		}

		snippet += "\n" + utils.LanguageBlock(file.Content, language)
	}

	if !file.Spoiler {
		return snippet
	}

	return utils.Spoiler(snippet)
}
