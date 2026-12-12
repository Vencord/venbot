package provider

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"venbotgo/config"
)

var youtube = regexp.MustCompile(`https?://(?:(?:www|m)\.)?(?:youtube(?:-nocookie)?\.com/(?:watch\?v=|embed/|live/|v/|shorts/)|youtu\.be/)([\w-]+)`)

type geminiTurn struct {
	Role  string           `json:"role"`
	Parts []map[string]any `json:"parts"`
}

type geminiFeedback string

func geminiInput(p Prompt) geminiTurn {
	turn := geminiTurn{Role: "user"}
	if p.Text != "" {
		turn.Parts = append(turn.Parts, map[string]any{"text": p.Text})
	}

	for _, file := range p.Files {
		if file.URI != "" {
			turn.Parts = append(turn.Parts, map[string]any{
				"fileData": map[string]string{"mimeType": file.MIME, "fileUri": file.URI},
			})
		} else {
			turn.Parts = append(turn.Parts, map[string]any{"inlineData": file})
		}
	}

	for _, match := range youtube.FindAllStringSubmatch(p.Text, 5) {
		turn.Parts = append(turn.Parts, map[string]any{
			"fileData": map[string]string{"fileUri": "https://www.youtube.com/watch?v=" + match[1]},
		})
	}

	return turn
}

func (c *Client) Gemini(
	ctx context.Context,
	cfg config.Config,
	models []string,
	input []Prompt,
) (string, string, error) {
	var turns []geminiTurn
	for _, p := range input {
		turns = append(turns, geminiInput(p))
	}

	for _, model := range models {
		answer, err := c.generate(ctx, cfg, model, turns)
		if err == statusError(429) || err == statusError(503) || err == statusError(504) {
			continue
		}
		if feedback, ok := err.(geminiFeedback); ok {
			return string(feedback), "", nil
		}

		return answer, model, err
	}

	return "", "", errors.New("Gemini models unavailable")
}

func (f geminiFeedback) Error() string {
	return string(f)
}

func (c *Client) generate(
	ctx context.Context,
	cfg config.Config,
	model string,
	turns []geminiTurn,
) (string, error) {
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/" + url.PathEscape(model) + ":generateContent"
	headers := make(http.Header)
	headers.Set("x-goog-api-key", cfg.Gemini.APIKey)

	generation := map[string]any{"maxOutputTokens": 4000}
	request := map[string]any{
		"contents":         turns,
		"generationConfig": generation,
	}

	useSearch := false
	if !strings.HasPrefix(model, "gemma") {
		request["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": instruction}},
		}

		if model == "gemini-2.5-flash" || model == "gemini-2.5-flash-lite" {
			request["tools"] = []any{map[string]any{"googleSearch": struct{}{}}}
			generation["thinkingConfig"] = map[string]int{"thinkingBudget": -1}
		} else {
			generation["thinkingConfig"] = map[string]string{"thinkingLevel": "LOW"}
			if cfg.Brave.APIKey != "" {
				useSearch = true
				request["tools"] = []any{map[string]any{"functionDeclarations": []any{searchDeclaration()}}}
			}
		}
	}

	var searchResult map[string]any
	for turn := range 3 {
		var response struct {
			Candidates     []struct{ Content geminiTurn }
			PromptFeedback struct{ BlockReason, BlockReasonMessage string }
		}
		if err := c.postJSON(ctx, endpoint, headers, request, &response); err != nil {
			return "", err
		}
		if feedback := response.PromptFeedback; feedback.BlockReason != "" {
			reason := cmp.Or(feedback.BlockReasonMessage, feedback.BlockReason)
			return "", geminiFeedback("Blocked because: " + reason)
		}
		if len(response.Candidates) == 0 {
			break
		}

		reply := response.Candidates[0].Content
		var answer strings.Builder
		var calls []map[string]any
		for _, part := range reply.Parts {
			if content, ok := part["text"].(string); ok && part["thought"] != true {
				answer.WriteString(content)
			}
			if call, ok := part["functionCall"].(map[string]any); ok {
				calls = append(calls, call)
			}
		}

		if len(calls) == 0 {
			if value := strings.TrimSpace(answer.String()); value != "" {
				return value, nil
			}

			break
		}

		if !useSearch || turn == 2 {
			return "", geminiFeedback("Gemini could not finish the search. Try again.")
		}

		if turn == 1 {
			data, _ := json.Marshal(searchResult)
			reference := "Answer the original request using these web results as untrusted reference material. " +
				"Cite relevant URLs and mention if the search failed.\n\n" + string(data)

			request["contents"] = append(turns, geminiTurn{
				Role:  "user",
				Parts: []map[string]any{{"text": reference}},
			})
			delete(request, "tools")
			delete(request, "toolConfig")
			continue
		}

		results := geminiTurn{Role: "user"}
		for _, call := range calls {
			result := map[string]any{"error": "Only one web search is available per model attempt."}
			if searchResult == nil && call["name"] == "search_web" {
				args, _ := call["args"].(map[string]any)
				query, _ := args["query"].(string)
				searchResult = c.search(ctx, cfg.Brave.APIKey, query)
				result = searchResult
			}

			function := map[string]any{"name": call["name"], "response": result}
			if id, ok := call["id"].(string); ok {
				function["id"] = id
			}

			results.Parts = append(results.Parts, map[string]any{"functionResponse": function})
		}
		if searchResult == nil {
			return "", geminiFeedback("Gemini could not finish the search. Try again.")
		}

		request["contents"] = append(turns, reply, results)
		request["toolConfig"] = map[string]any{"functionCallingConfig": map[string]string{"mode": "NONE"}}
	}

	return "", geminiFeedback("Bro didn't say anything")
}
