package provider

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	translateAPIKey = "AIzaSyDLEeFI5OtFBwYBIoK_jj5m32rZK5CkCXA"
	tenorAPIKey     = "AIzaSyACvEq5cnT7AcHpDdj64SE3TJZRhW-iHuo"
)

type Translation struct {
	Source string `json:"sourceLanguage"`
	Text   string `json:"translation"`
}

func (c *Client) Translate(ctx context.Context, text, from, to string) (Translation, error) {
	params := url.Values{
		"key":                  {translateAPIKey},
		"params.client":        {"gtx"},
		"dataTypes":            {"TRANSLATION"},
		"query.sourceLanguage": {from},
		"query.targetLanguage": {to},
		"query.text":           {text},
	}

	endpoint := "https://translate-pa.googleapis.com/v1/translate?" + params.Encode()
	var out Translation
	err := c.getJSON(ctx, endpoint, 128<<10, &out)
	if err != nil && ctx.Err() == nil {
		err = c.getJSON(ctx, endpoint, 128<<10, &out)
	}

	if err == nil && out.Text == "" {
		err = errors.New("empty translation")
	}

	return out, err
}

func (c *Client) Wolfram(ctx context.Context, appID, input string) string {
	params := url.Values{"appid": {appID}, "i": {input}}
	data, err := c.Download(ctx, "https://api.wolframalpha.com/v1/result?"+params.Encode(), 64<<10)

	result := strings.TrimSuffix(strings.TrimPrefix(string(data), "\""), "\"")
	if err != nil || result == "" || strings.Contains(result, appID) {
		return "No result"
	}

	return result
}

func (c *Client) Cook(ctx context.Context, first, second string) (string, error) {
	params := url.Values{
		"key":           {tenorAPIKey},
		"client_key":    {"emoji_kitchen_funbox"},
		"q":             {first + "_" + second},
		"collection":    {"emoji_kitchen_v6"},
		"contentfilter": {"high"},
	}

	var data struct {
		Results []struct{ URL string }
	}
	err := c.getJSON(ctx, "https://tenor.googleapis.com/v2/featured?"+params.Encode(), 1<<20, &data)
	if err != nil || len(data.Results) == 0 {
		return "", err
	}

	return data.Results[0].URL, nil
}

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
