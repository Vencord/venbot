package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"venbotgo/config"
)

var toolMarkup = regexp.MustCompile(`(?i)</?(tool_calls?|function(_call)?|parameter)\b`)

type qwenMessage struct {
	Role    string     `json:"role"`
	Content any        `json:"content"`
	Calls   []toolCall `json:"tool_calls,omitempty"`
	CallID  string     `json:"tool_call_id,omitempty"`
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func qwenInput(p Prompt) qwenMessage {
	if len(p.Files) == 0 {
		return qwenMessage{Role: "user", Content: p.Text}
	}

	parts := []map[string]any{
		{"type": "text", "text": p.Text},
	}

	for _, file := range p.Files {
		src := "data:" + file.MIME + ";base64," + base64.StdEncoding.EncodeToString(file.Data)
		parts = append(parts, map[string]any{
			"type":      "image_url",
			"image_url": map[string]string{"url": src},
		})
	}

	return qwenMessage{Role: "user", Content: parts}
}

func (c *Client) Qwen(ctx context.Context, cfg config.Config, input []Prompt, progress func(string)) (string, error) {
	endpoint := strings.TrimRight(cfg.Qwen.BaseURL, "/") + "/chat/completions"
	headers := make(http.Header)
	if cfg.Qwen.APIKey != "" {
		headers.Set("Authorization", "Bearer "+cfg.Qwen.APIKey)
	}

	messages := []qwenMessage{{Role: "system", Content: instruction}}
	for _, p := range input {
		messages = append(messages, qwenInput(p))
	}

	tools := newTools(cfg)
	retried := false

	for turn := range 5 {
		request := map[string]any{
			"model":                cfg.Qwen.Model,
			"messages":             messages,
			"cache_prompt":         true,
			"max_tokens":           4000,
			"chat_template_kwargs": map[string]string{"reasoning_effort": "low"},
			"tool_choice":          "none",
		}

		available := tools.available()
		if turn < 4 && len(available) > 0 {
			request["tools"] = available
			request["tool_choice"] = "auto"
		}

		var result struct {
			Choices []struct{ Message qwenMessage }
		}
		if err := c.postJSON(ctx, endpoint, headers, request, &result); err != nil {
			return "", err
		}
		if len(result.Choices) == 0 {
			return "Qwen returned an empty response.", nil
		}

		msg := result.Choices[0].Message
		validCalls := len(msg.Calls) > 0 && !slices.ContainsFunc(msg.Calls, func(call toolCall) bool {
			return call.ID == "" || call.Function.Name == ""
		})

		if validCalls && turn < 4 && len(available) > 0 {
			messages = append(messages, msg)

			for _, call := range msg.Calls {
				result := tools.run(ctx, c, call, progress)
				data, _ := json.Marshal(result)
				messages = append(messages, qwenMessage{
					Role:    "tool",
					CallID:  call.ID,
					Content: string(data),
				})
			}

			progress("Reviewing the tool results...")
			continue
		}

		answer, _ := msg.Content.(string)
		if len(msg.Calls) == 0 && !toolMarkup.MatchString(answer) {
			if strings.TrimSpace(answer) == "" {
				return "Qwen returned an empty response.", nil
			}

			return strings.TrimSpace(answer), nil
		}

		if retried {
			break
		}

		retried = true
		messages = append(messages, qwenMessage{
			Role: "user",
			Content: "Please finish my original request. Call an available tool through the tool interface if needed, " +
				"or answer in plain text.",
		})
	}

	return "Qwen could not finish the tool request.", nil
}
