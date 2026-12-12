package commands

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/cespare/xxhash/v2"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/text/unicode/runenames"
)

func (r *Registry) addLookups() {
	var names map[rune]string
	var loadNames sync.Once

	r.add(Command{
		Name:        "chars",
		Category:    "Misc",
		Aliases:     []string{"ch", "charinfo", "char-info"},
		Description: "Inspect the unicode characters in a string",
		Usage:       "<text>",
		Raw:         true,
		Options:     discord.CommandOptions{stringOption("text", "Text to inspect", true)},
		Menu:        "Inspect characters",
		MenuType:    discord.MessageCommand,
		Run: func(ctx context.Context, in Input) api.SendMessageData {
			value := strings.ReplaceAll(in.Values["text"], "\n", "")
			if value == "" && in.Quote != nil {
				value = in.Quote.Content
			}
			if value == "" {
				return text("https://www.youtube.com/watch?v=hiRacdl02w4")
			}

			loadNames.Do(func() {
				names = r.unicodeNames(ctx)
			})

			return chars(value, names)
		},
	})

	r.add(Command{
		Name:        "intl",
		Category:    "Info",
		Aliases:     []string{"hash"},
		Description: "Look up or hash an Intl key. Works both ways",
		Usage:       "<hash or key>",

		Options: discord.CommandOptions{
			stringOption("key", "Localization key or hash", true),
			&discord.BooleanOption{OptionName: "hash", Description: "Also hash unknown six-character strings"},
		},

		Run: r.intl,
	})
}

func (r *Registry) unicodeNames(ctx context.Context) map[rune]string {
	const source = "https://www.unicode.org/Public/UCD/latest/ucd/UnicodeData.txt"
	data, err := r.provider.Download(ctx, source, 8<<20)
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
	if length(output) > 2000 {
		return text("Result too long D:")
	}

	return text(output)
}

var intlKey = regexp.MustCompile("^[A-Z0-9_]+$")

func (r *Registry) intl(ctx context.Context, in Input) api.SendMessageData {
	key := in.Values["key"]
	if key == "" && in.Prefix != "" {
		return api.SendMessageData{}
	}
	if key == "" {
		return text("Give me an Intl key or hash.")
	}

	value, err := r.provider.Lookup(ctx, key)
	if value != "" {
		return text(value)
	}

	if length(key) != 6 || intlKey.MatchString(key) || in.Alias == "hash" || in.Values["hash"] == "true" {
		var digest [8]byte
		binary.LittleEndian.PutUint64(digest[:], xxhash.Sum64String(key))
		return text(base64.RawStdEncoding.EncodeToString(digest[:])[:6])
	}

	if err != nil {
		return text("The Intl mapping is unavailable. Try again later.")
	}

	return text("Nothing found :(")
}
