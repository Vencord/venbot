package media

import (
	"context"
	"net/http"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"

	"venbotgo/commands"
	"venbotgo/utils"
)

func (r group) addMinky() {
	r.Add(commands.Command{
		Name:        "minky",
		Category:    category,
		Aliases:     []string{"mink", "minker"},
		Description: "minker",
		Run:         r.mink,
	})
}

func (r group) mink(ctx context.Context, _ commands.Input) api.SendMessageData {
	data, err := r.Provider.Download(ctx, "https://minky.materii.dev", 8<<20)
	if err != nil || !strings.HasPrefix(http.DetectContentType(data), "image/") {
		return utils.Text("no mink :(")
	}

	return utils.File("mink.jpeg", data)
}
