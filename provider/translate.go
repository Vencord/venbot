package provider

import (
	"context"
	"errors"
	"net/url"
)

const translateAPIKey = "AIzaSyDLEeFI5OtFBwYBIoK_jj5m32rZK5CkCXA"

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
