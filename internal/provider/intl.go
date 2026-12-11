package provider

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"
)

type keyMap struct {
	sync.Mutex
	values  map[string]string
	refresh time.Time
}

func (c *Client) Lookup(ctx context.Context, key string) (string, error) {
	cache := c.keys
	cache.Lock()
	defer cache.Unlock()

	if time.Now().After(cache.refresh) {
		var values map[string]string
		err := c.getJSON(ctx, "https://sadan.zip/assets/key-mappings.json", 16<<20, &values)
		if err != nil || len(values) == 0 {
			cache.refresh = time.Now().Add(time.Minute)
		} else {
			both := maps.Clone(values)
			for name, hash := range values {
				both[hash] = name
			}

			cache.values = both
			cache.refresh = time.Now().Add(time.Hour)
		}
	}

	if cache.values == nil {
		return "", errors.New("no localization mapping available")
	}

	return cache.values[key], nil
}
