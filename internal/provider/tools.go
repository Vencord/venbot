package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"venbotgo/internal/config"
)

type webTools struct {
	cfg      config.Config
	searches int
	pages    int
}

func newTools(cfg config.Config) webTools {
	tools := webTools{cfg: cfg}
	if cfg.Brave.APIKey != "" {
		tools.searches = 1
	}
	if cfg.PageProxy.URL != "" && cfg.PageProxy.Secret != "" {
		tools.pages = 2
	}

	return tools
}

func declaration(name, description, arg string) map[string]any {
	return map[string]any{
		"name":        name,
		"description": description,
		"parameters": map[string]any{
			"type":       "object",
			"properties": map[string]any{arg: map[string]string{"type": "string"}},
			"required":   []string{arg},
		},
	}
}

func searchDeclaration() map[string]any {
	return declaration("search_web", "Search public web pages for current facts. Keep private information out of queries.", "query")
}

func (t webTools) available() []map[string]any {
	var definitions []map[string]any
	if t.searches > 0 {
		definitions = append(definitions, searchDeclaration())
	}
	if t.pages > 0 {
		definitions = append(definitions, declaration("fetch_page", "Read a specific public HTTP or HTTPS page.", "url"))
	}

	var tools []map[string]any
	for _, definition := range definitions {
		tools = append(tools, map[string]any{"type": "function", "function": definition})
	}

	return tools
}

func (t *webTools) run(ctx context.Context, c *Client, call toolCall, progress func(string)) map[string]any {
	var args map[string]string
	if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil || args == nil {
		return map[string]any{"error": "Tool arguments must be a JSON object."}
	}

	name := call.Function.Name
	switch {
	case name == "search_web" && t.searches > 0:
		progress("Searching the web...")
		t.searches--
		return c.search(ctx, t.cfg.Brave.APIKey, args["query"])
	case name == "fetch_page" && t.pages > 0:
		progress("Reading a web page...")
		t.pages--
		return c.page(ctx, t.cfg, args["url"])
	default:
		return map[string]any{"error": "That tool is unavailable. Use an offered tool or answer with the information you have."}
	}
}

func (c *Client) search(ctx context.Context, key, query string) map[string]any {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 600 {
		return map[string]any{"error": "Invalid search query."}
	}

	params := url.Values{
		"q":                        {query},
		"maximum_number_of_urls":   {"5"},
		"maximum_number_of_tokens": {"2048"},
		"safesearch":               {"strict"},
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.search.brave.com/res/v1/llm/context?"+params.Encode(), nil)
	if err != nil {
		return map[string]any{"error": "Invalid search request."}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Subscription-Token", key)

	data, err := c.request(req, 256<<10)
	var result struct {
		Grounding struct{ Generic []json.RawMessage }
	}
	if err != nil || json.Unmarshal(data, &result) != nil {
		return map[string]any{"error": "Web search is currently unavailable."}
	}

	return map[string]any{"results": result.Grounding.Generic}
}

var mainContent = regexp.MustCompile(`(?is)<main\b[^<>]*>(.*?)(?:</main>|$)`)
var markup = regexp.MustCompile(`(?is)<script\b.*?</script>|<style\b.*?</style>|<head\b.*?</head>|<svg\b.*?</svg>|<!--.*?-->|<[^<>]+>`)

func (c *Client) page(ctx context.Context, cfg config.Config, input string) map[string]any {
	target, err := url.Parse(input)
	if err != nil || target.Hostname() == "" || target.User != nil || target.Scheme != "https" && target.Scheme != "http" {
		return map[string]any{"error": "Expected a public HTTP or HTTPS URL."}
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.PageProxy.URL, nil)
	if err != nil {
		return map[string]any{"error": "Page proxy unavailable."}
	}

	query := req.URL.Query()
	query.Set("url", target.String())
	req.URL.RawQuery = query.Encode()
	req.Header.Set("Secret", cfg.PageProxy.Secret)

	data, headers, err := c.exchange(req, 2<<20)
	if errors.Is(err, ErrTooLarge) {
		return map[string]any{"error": "The page is too large to read."}
	}
	if status, ok := err.(statusError); ok {
		return map[string]any{"error": fmt.Sprintf("Page request failed (HTTP %d).", status)}
	}
	if err != nil {
		return map[string]any{"error": "Could not fetch the page."}
	}

	kind := strings.ToLower(headers.Get("Content-Type"))
	if !strings.HasPrefix(kind, "text/") && !strings.Contains(kind, "json") && !strings.Contains(kind, "xml") {
		return map[string]any{"error": "The URL did not return a text page."}
	}

	content := string(data)
	if strings.Contains(kind, "html") {
		if main := mainContent.FindStringSubmatch(content); main != nil {
			content = main[1]
		}

		content = html.UnescapeString(markup.ReplaceAllString(content, " "))
		content = strings.Join(strings.Fields(content), " ")
	}

	text := []rune(content)
	return map[string]any{"url": target.String(), "text": string(text[:min(16000, len(text))])}
}
