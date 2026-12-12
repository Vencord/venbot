package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type remoteFile struct {
	Name  string
	URI   string
	State string
}

func (c *Client) Upload(ctx context.Context, key string, part File) (File, error) {
	const endpoint = "https://generativelanguage.googleapis.com/upload/v1beta/files"
	metadata := strings.NewReader(`{"file":{"display_name":"Discord attachment"}}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, metadata)
	if err != nil {
		return File{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", key)
	req.Header.Set("X-Goog-Upload-Protocol", "resumable")
	req.Header.Set("X-Goog-Upload-Command", "start")
	req.Header.Set("X-Goog-Upload-Header-Content-Type", part.MIME)
	req.Header.Set("X-Goog-Upload-Header-Content-Length", strconv.Itoa(len(part.Data)))

	_, headers, err := c.exchange(req, 64<<10)
	if err != nil {
		return File{}, err
	}

	location := headers.Get("X-Goog-Upload-URL")
	req, err = http.NewRequestWithContext(ctx, http.MethodPost, location, bytes.NewReader(part.Data))
	if err != nil || req.URL.Scheme != "https" {
		return File{}, errors.New("missing upload location")
	}

	req.Header.Set("X-Goog-Upload-Offset", "0")
	req.Header.Set("X-Goog-Upload-Command", "upload, finalize")

	data, err := c.request(req, 64<<10)
	if err != nil {
		return File{}, err
	}

	var result struct{ File remoteFile }
	if err := json.Unmarshal(data, &result); err != nil {
		return File{}, err
	}

	file := result.File
	for file.State == "PROCESSING" || file.State == "STATE_UNSPECIFIED" {
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return File{}, ctx.Err()
		}

		endpoint := "https://generativelanguage.googleapis.com/v1beta/" + file.Name
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return File{}, err
		}
		req.Header.Set("X-Goog-Api-Key", key)

		data, err := c.request(req, 64<<10)
		if err != nil {
			return File{}, err
		}
		if err := json.Unmarshal(data, &file); err != nil {
			return File{}, err
		}
	}

	if file.State != "ACTIVE" || file.URI == "" {
		return File{}, errors.New("file processing failed")
	}

	return File{MIME: part.MIME, URI: file.URI}, nil
}
