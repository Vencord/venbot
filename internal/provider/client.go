package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	http  *http.Client
	slots chan struct{}
	keys  *keyMap
}

func New() *Client {
	return &Client{
		http: &http.Client{
			Timeout: 3 * time.Minute,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) > 4 || via[0].Method != http.MethodGet || len(via[0].Header) > 0 {
					return http.ErrUseLastResponse
				}

				return nil
			},
		},
		slots: make(chan struct{}, 8),
		keys:  &keyMap{},
	}
}

var ErrTooLarge = errors.New("response too large")

func (c *Client) request(req *http.Request, limit int64) ([]byte, error) {
	data, _, err := c.exchange(req, limit)
	return data, err
}

func (c *Client) exchange(req *http.Request, limit int64) ([]byte, http.Header, error) {
	data, resp, err := c.fetch(c.http, req, limit)
	if err != nil {
		return nil, nil, err
	}

	return data, resp.Header, nil
}

func (c *Client) fetch(client *http.Client, req *http.Request, limit int64) ([]byte, *http.Response, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() {
			<-c.slots
		}()
	case <-req.Context().Done():
		return nil, nil, req.Context().Err()
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, statusError(resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return nil, nil, ErrTooLarge
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(data)) > limit {
		return nil, nil, ErrTooLarge
	}

	return data, resp, err
}

func (c *Client) Download(ctx context.Context, url string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return c.request(req, limit)
}

func (c *Client) getJSON(ctx context.Context, url string, limit int64, out any) error {
	data, err := c.Download(ctx, url, limit)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, out)
}

type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("upstream returned HTTP %d", e)
}

func (c *Client) postJSON(ctx context.Context, endpoint string, headers http.Header, body, out any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}

	req.Header = headers
	req.Header.Set("Content-Type", "application/json")

	response, err := c.request(req, 2<<20)
	if err != nil {
		return err
	}

	return json.Unmarshal(response, out)
}
