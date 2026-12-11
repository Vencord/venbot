package bot

import (
	"embed"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

//go:embed emojis/*.png
var icons embed.FS

func loadEmoji(client *api.Client, app discord.AppID) (map[string]discord.Emoji, error) {
	endpoint := api.EndpointApplications + app.String() + "/emojis"

	var list struct {
		Items []discord.Emoji `json:"items"`
	}
	if err := client.RequestJSON(&list, "GET", endpoint); err != nil {
		report("list application emoji", err)
		return nil, fmt.Errorf("could not load application emoji for %s", app)
	}

	result := make(map[string]discord.Emoji)
	for _, emoji := range list.Items {
		result[emoji.Name] = emoji
	}

	entries, err := icons.ReadDir("emojis")
	if err != nil {
		return nil, fmt.Errorf("list embedded emoji: %w", err)
	}

	var missing []string
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".png")
		if !result[name].ID.IsValid() {
			missing = append(missing, name)
		}
	}

	if len(missing) == 0 {
		return result, nil
	}

	fmt.Printf("EmojiManager: (%d emojis to upload)\n", len(missing))
	for _, name := range missing {
		image, err := icons.ReadFile("emojis/" + name + ".png")
		if err != nil {
			return nil, fmt.Errorf("read emoji %s: %w", name, err)
		}

		body := map[string]string{
			"name":  name,
			"image": "data:image/png;base64," + base64.StdEncoding.EncodeToString(image),
		}

		var emoji discord.Emoji
		if err := client.RequestJSON(&emoji, "POST", endpoint, httputil.WithJSONBody(body)); err != nil {
			report("upload application emoji", err)
			return nil, fmt.Errorf("could not upload application emoji %s", name)
		}
		if !emoji.ID.IsValid() || emoji.Name != name {
			return nil, fmt.Errorf("invalid response for application emoji %s", name)
		}

		result[name] = emoji
	}

	fmt.Println("EmojiManager: Uploaded all emojis")
	return result, nil
}
