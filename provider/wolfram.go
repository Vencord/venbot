package provider

import (
	"context"
	"net/url"
	"strings"
)

func (c *Client) Wolfram(ctx context.Context, appID, input string) string {
	params := url.Values{"appid": {appID}, "i": {input}}
	data, err := c.Download(ctx, "https://api.wolframalpha.com/v1/result?"+params.Encode(), 64<<10)

	result := strings.TrimSuffix(strings.TrimPrefix(string(data), "\""), "\"")
	if err != nil || result == "" || strings.Contains(result, appID) {
		return "No result"
	}

	return result
}
