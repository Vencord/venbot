package bot

import (
	"embed"
	"encoding/base64"
	"log"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

//go:embed emojis/*.png
var icons embed.FS

func loadEmoji(client *api.Client, app discord.AppID) map[string]discord.Emoji {
	endpoint := api.EndpointApplications + app.String() + "/emojis"

	var list struct {
		Items []discord.Emoji `json:"items"`
	}
	if err := client.RequestJSON(&list, "GET", endpoint); err != nil {
		log.Print("Application emoji unavailable, using text")
		return nil
	}

	result := make(map[string]discord.Emoji)
	for _, emoji := range list.Items {
		result[emoji.Name] = emoji
	}

	entries, _ := icons.ReadDir("emojis")
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".png")
		if result[name].ID.IsValid() {
			continue
		}

		image, err := icons.ReadFile("emojis/" + entry.Name())
		if err != nil {
			continue
		}

		body := map[string]string{
			"name":  name,
			"image": "data:image/png;base64," + base64.StdEncoding.EncodeToString(image),
		}

		var emoji discord.Emoji
		if err := client.RequestJSON(&emoji, "POST", endpoint, httputil.WithJSONBody(body)); err != nil {
			report("application emoji upload", err)
			continue
		}

		result[name] = emoji
	}

	return result
}
