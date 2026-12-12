package info

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"regexp"

	"github.com/cespare/xxhash/v2"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"

	"venbotgo/commands"
	"venbotgo/utils"
)

var intlKey = regexp.MustCompile("^[A-Z0-9_]+$")

func (r group) addIntl() {
	r.Add(commands.Command{
		Name:        "intl",
		Category:    category,
		Aliases:     []string{"hash"},
		Description: "Look up or hash an Intl key. Works both ways",
		Usage:       "<hash or key>",

		Options: discord.CommandOptions{
			commands.StringOption("key", "Localization key or hash", true),
			&discord.BooleanOption{
				OptionName:  "hash",
				Description: "Also hash unknown six-character strings",
			},
		},

		Run: r.intl,
	})
}

func (r group) intl(ctx context.Context, in commands.Input) api.SendMessageData {
	key := in.Values["key"]
	if key == "" && in.Prefix != "" {
		return api.SendMessageData{}
	}
	if key == "" {
		return utils.Text("Give me an Intl key or hash.")
	}

	value, err := r.Provider.Lookup(ctx, key)
	if value != "" {
		return utils.Text(value)
	}

	forceHash := in.Alias == "hash" || in.Values["hash"] == "true"
	if utils.UTF16Len(key) != 6 || intlKey.MatchString(key) || forceHash {
		var digest [8]byte
		binary.LittleEndian.PutUint64(digest[:], xxhash.Sum64String(key))
		return utils.Text(base64.RawStdEncoding.EncodeToString(digest[:])[:6])
	}

	if err != nil {
		return utils.Text("The Intl mapping is unavailable. Try again later.")
	}

	return utils.Text("Nothing found :(")
}
