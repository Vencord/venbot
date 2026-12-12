package bot

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (b *bot) restartFile() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(cache, "venbotgo", "restart-"+b.appID.String()), nil
}

func (b *bot) restart(sent *discord.Message) {
	// The service manager restarts the process after a clean exit.
	defer b.stop()

	if sent.Flags&discord.EphemeralMessage != 0 {
		return
	}

	path, err := b.restartFile()
	if err == nil {
		err = os.MkdirAll(filepath.Dir(path), 0700)
	}
	if err == nil {
		ids := fmt.Sprintf("%s %s", sent.ChannelID, sent.ID)
		err = os.WriteFile(path, []byte(ids), 0600)
	}
	if err != nil {
		log.Printf("Could not save restart notice: %v", err)
	}
}

func (b *bot) finishRestart(client *api.Client) {
	path, err := b.restartFile()
	if err != nil {
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if err := os.Remove(path); err != nil {
		log.Printf("Could not clear restart notice: %v", err)
		return
	}

	var channel discord.ChannelID
	var message discord.MessageID
	if _, err := fmt.Sscan(string(data), &channel, &message); err != nil {
		return
	}

	const greeting = "hiiii :3"
	if _, err := client.EditMessage(channel, message, greeting); err != nil {
		if _, err := client.SendMessage(channel, greeting); err != nil {
			report("restart notice", err)
		}
	}
}
