package utilities

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/text/unicode/runenames"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addChars() {
	var names map[rune]string
	var loadNames sync.Once

	r.Add(commands.Command{
		Name:        "chars",
		Category:    category,
		Aliases:     []string{"ch", "charinfo", "char-info"},
		Description: "Inspect the unicode characters in a string",
		Usage:       "<text>",
		Raw:         true,
		Options:     discord.CommandOptions{commands.StringOption("text", "Text to inspect", true)},
		Menu:        "Inspect characters",
		MenuType:    discord.MessageCommand,

		Run: func(ctx context.Context, in commands.Input) api.SendMessageData {
			value := strings.ReplaceAll(in.Values["text"], "\n", "")
			if value == "" && in.Quote != nil {
				value = in.Quote.Content
			}
			if value == "" {
				return utils.Text("https://www.youtube.com/watch?v=hiRacdl02w4")
			}

			loadNames.Do(func() {
				names = r.unicodeNames(ctx)
			})

			return chars(value, names)
		},
	})
}

func (r group) unicodeNames(ctx context.Context) map[rune]string {
	const source = "https://www.unicode.org/Public/UCD/latest/ucd/UnicodeData.txt"
	data, err := r.Provider.Download(ctx, source, 8<<20)
	if err != nil {
		return nil
	}

	names := make(map[rune]string)
	for line := range strings.SplitSeq(string(data), "\n") {
		code, rest, _ := strings.Cut(line, ";")
		name, _, ok := strings.Cut(rest, ";")
		if !ok {
			continue
		}

		point, err := strconv.ParseUint(code, 16, 32)
		if err == nil {
			names[rune(point)] = name
		}
	}

	return names
}

func chars(value string, names map[rune]string) api.SendMessageData {
	var result strings.Builder
	result.WriteString("\u200b")

	for _, char := range value {
		name := names[char]
		if len(names) == 0 {
			name = runenames.Name(char)
		}
		if name == "" {
			name = "?"
		}

		glyph := string(char)
		if unicode.IsControl(char) || unicode.Is(unicode.Bidi_Control, char) {
			glyph = fmt.Sprintf("%U", char)
		}

		fmt.Fprintf(&result, "``\u200b %s \u200b`` %s\n", glyph, name)
	}

	output := strings.TrimSuffix(result.String(), "\n")
	if utils.UTF16Len(output) > 2000 {
		return utils.Text("Result too long D:")
	}

	return utils.Text(output)
}
