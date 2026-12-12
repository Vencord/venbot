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
		Description: "Preview lines or send whole files from GitHub, GitLab, Gitea or Forgejo",
		Usage:       "<link> [link] [link]",
		Raw:         true,

		Options: discord.CommandOptions{
			stringOption("links", "Up to three file links. Add #L5 or #L5-L10 to preview specific lines", true),
		},

		Run: r.manualCodePreview,
	})
}

func (r *Registry) manualCodePreview(ctx context.Context, in Input) api.SendMessageData {
	files := r.provider.CodeLines(ctx, in.Values["links"], true)
	if len(files) == 0 {
		return text("Couldn't preview any files. Use public file links, optionally ending in #L5 or #L5-L10.")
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

		out.Files = append(out.Files, attachment(name, result.WholeFile))
	}

	content, err := formatSnippets(files)
	if err != nil {
		content = err.Error()
	}

	out.Content = content
	return out
}

func (r *Registry) CodePreview(ctx context.Context, links string) (string, error) {
	return formatSnippets(r.provider.CodeLines(ctx, links, false))
}

func formatSnippets(files []provider.CodeSnippet) (string, error) {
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
	linkEscapes    = strings.NewReplacer("(", "%28", ")", "%29", "\\", "%5C")
	pathMarkup     = regexp.MustCompile(`[\\*_~|<>\[\]\x60]`)
)

func formatSnippet(file provider.CodeSnippet) string {
	label := strings.Join(strings.Fields(file.Path), " ")
	label = pathMarkup.ReplaceAllString(label, `\$0`)
	snippet := "**[" + label + "](<" + linkEscapes.Replace(file.SourceURL) + ">)**"

	if file.WholeFile == nil {
		name := path.Base(file.Path)
		language := name[strings.LastIndexByte(name, '.')+1:]
		if !codeLanguage.MatchString(language) {
			language = ""
		}

		snippet += "\n" + languageBlock(file.Content, language)
	}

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
