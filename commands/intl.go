package commands

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"regexp"

	"github.com/cespare/xxhash/v2"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

var intlKey = regexp.MustCompile("^[A-Z0-9_]+$")

func (r *Registry) addIntl() {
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
