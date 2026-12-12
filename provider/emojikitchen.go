package provider

import (
	"context"
	"net/url"
)

const tenorAPIKey = "AIzaSyACvEq5cnT7AcHpDdj64SE3TJZRhW-iHuo"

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
