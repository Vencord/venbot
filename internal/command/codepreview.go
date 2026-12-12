package command

import (
	"context"
	"errors"
	"path"
	"regexp"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/internal/provider"
)

func (r *Registry) addCodePreview() {
	r.add(Command{
		Name:        "codepreview",
		Category:    "Misc",
		Description: "Preview lines from GitHub, GitLab, Gitea or Forgejo",
		Usage:       "<link> [link] [link]",
		Raw:         true,

		Options: discord.CommandOptions{
			stringOption("links", "Up to three file links with line numbers, e.g. #L5 or #L5-L10", true),
		},

		Run: func(ctx context.Context, in Input) api.SendMessageData {
			content, err := r.CodePreview(ctx, in.Values["links"])
			if err != nil {
				return text(err.Error())
			}

			return text(content)
		},
	})
}

func (r *Registry) CodePreview(ctx context.Context, links string) (string, error) {
	files := r.provider.CodeLines(ctx, links)
	if len(files) == 0 {
		return "", errors.New("Couldn't preview any lines. Use public file links ending in #L5 or #L5-L10.")
	}

	var preview strings.Builder
	for _, file := range files {
		if preview.Len() > 0 {
			preview.WriteString("\n\n")
		}

		file.Content = stripIndent(file.Content)
		if length(file.Content) > 2000 {
			return "", previewTooLong
		}

		preview.WriteString(formatSnippet(file))
	}

	if length(preview.String()) > 2000 {
		return "", previewTooLong
	}

	return preview.String(), nil
}

var (
	previewTooLong = errors.New("That preview is too long. Try fewer lines or links.")
	codeLanguage   = regexp.MustCompile(`^\w+$`)
	pathMarkup     = regexp.MustCompile(`[\\*_~|<>\[\]\x60]`)
)

func formatSnippet(file provider.CodeSnippet) string {
	name := path.Base(file.Path)
	language := name[strings.LastIndexByte(name, '.')+1:]
	if !codeLanguage.MatchString(language) {
		language = ""
	}

	label := strings.Join(strings.Fields(file.Path), " ")
	label = pathMarkup.ReplaceAllString(label, `\$0`)
	snippet := "**" + label + "**\n" + languageBlock(file.Content, language)
	if !file.Spoiler {
		return snippet
	}

	for strings.Contains(snippet, "||") {
		snippet = strings.ReplaceAll(snippet, "||", "|\u200b|")
	}

	return "||" + snippet + "||"
}

func stripIndent(content string) string {
	indent := len(content)
	for line := range strings.Lines(content) {
		if strings.TrimSpace(line) == "" {
			continue
		}

		width := len(line) - len(strings.TrimLeft(line, " \t"))
		if width == 0 {
			return strings.TrimSpace(content)
		}

		indent = min(indent, width)
	}

	var out strings.Builder
	for line := range strings.Lines(content) {
		if len(line) >= indent && strings.Trim(line[:indent], " \t") == "" {
			line = line[indent:]
		}

		out.WriteString(line)
	}

	return strings.TrimSpace(out.String())
}
