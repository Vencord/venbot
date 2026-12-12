package provider

import (
	"context"
	"sync"
	"time"
)

type Component struct {
	Name   string
	Status string
}

type Incident struct {
	ID      string
	Name    string
	Status  string
	Impact  string
	Updates []struct {
		Created time.Time `json:"created_at"`
		Status  string
		Body    string
	} `json:"incident_updates"`
}

func (c *Client) Status(ctx context.Context) ([]Component, []Incident) {
	const base = "https://discordstatus.com/api/v2/"
	var systems struct{ Components []Component }
	var history struct{ Incidents []Incident }

	var tasks sync.WaitGroup
	tasks.Go(func() {
		if err := c.getJSON(ctx, base+"components.json", 1<<20, &systems); err != nil {
			systems.Components = nil
		}
	})

	tasks.Go(func() {
		if err := c.getJSON(ctx, base+"incidents.json", 4<<20, &history); err != nil {
			history.Incidents = nil
		}
	})

	tasks.Wait()

	return systems.Components, history.Incidents
}
