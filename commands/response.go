package commands

import (
	"bytes"
	"strings"
	"unicode/utf16"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/sendpart"
)

func text(content string) api.SendMessageData {
	if length(content) > 2000 {
		return file("response.txt", []byte(content))
	}

	return api.SendMessageData{Content: content}
}

func attachment(name string, data []byte) sendpart.File {
	return sendpart.File{
		Name:   name,
		Reader: bytes.NewReader(data),
	}
}

func file(name string, data []byte) api.SendMessageData {
	return api.SendMessageData{
		Files: []sendpart.File{attachment(name, data)},
	}
}

func components(items ...discord.TopLevelComponent) api.SendMessageData {
	return api.SendMessageData{
		Flags:      discord.IsComponentsV2,
		Components: items,
	}
}

func display(content string) *discord.TextDisplayComponent {
	return &discord.TextDisplayComponent{Content: content}
}

func panel(top, bottom string) *discord.ContainerComponent {
	return &discord.ContainerComponent{
		Components: []discord.Component{
			display(top),
			&discord.SeparatorComponent{
				Spacing: discord.SeparatorComponentSpacingSmallPadding,
				Divider: false,
			},
			display(bottom),
		},
	}
}

func inlineCode(s string) string {
	return "``\u200b" + strings.ReplaceAll(s, "`", "\u200b`\u200b") + "\u200b``"
}

func embedSpaces(n int) string {
	return strings.Repeat(" \u200b", n)
}

func codeblock(s string) string {
	return languageBlock(s, "")
}

func languageBlock(s, language string) string {
	return "```" + language + "\n" + strings.ReplaceAll(s, "`", "`\u200b") + "```"
}

func length(s string) int {
	n := 0
	for _, char := range s {
		n += utf16.RuneLen(char)
	}

	return n
}

func truncate(s string, limit int) string {
	if length(s) <= limit {
		return s
	}

	remaining := limit - 3
	for i, char := range s {
		remaining -= utf16.RuneLen(char)
		if remaining < 0 {
			return s[:i] + "..."
		}
	}

	return s
}

func missingInput(in Input, fallback string) api.SendMessageData {
	if in.React == nil {
		return text(fallback)
	}

	in.React("❓")
	return api.SendMessageData{}
}
