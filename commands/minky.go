package commands

import (
	"context"
	"net/http"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
)

func (r *Registry) addMinky() {
	r.add(Command{
		Name:        "minky",
		Category:    "Misc",
		Aliases:     []string{"mink", "minker"},
		Description: "minker",
		Run:         r.mink,
	})
}

func (r *Registry) mink(ctx context.Context, _ Input) api.SendMessageData {
	data, err := r.provider.Download(ctx, "https://minky.materii.dev", 8<<20)
	if err != nil || !strings.HasPrefix(http.DetectContentType(data), "image/") {
		return text("no mink :(")
	}

	return file("mink.jpeg", data)
}
