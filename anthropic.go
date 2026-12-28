package captcha

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

const defaultAnthropicBaseURL = "https://api.anthropic.com"

type anthropicProvider struct {
	apiKey  string
	baseURL string
	model   string
}

func newAnthropicProvider(cfg Config) (*anthropicProvider, error) {
	if cfg.Model == "" {
		return nil, fmt.Errorf("anthropic: Model is required")
	}

	base := cfg.BaseURL
	if base == "" {
		base = defaultAnthropicBaseURL
	}

	return &anthropicProvider{
		apiKey:  cfg.APIKey,
		baseURL: base,
		model:   cfg.Model,
	}, nil
}

func (a *anthropicProvider) Name() string { return "anthropic" }

func (a *anthropicProvider) Call(imageData []byte, prompt string) (string, error) {
	b64 := base64.StdEncoding.EncodeToString(imageData)

	reqBody := anthropicRequest{
		Model:     a.model,
		MaxTokens: defaultMaxTokens,
		Messages: []anthropicMessage{{
			Role: "user",
			Content: []anthropicContentBlock{
				{Type: "text", Text: prompt},
				{Type: "image", Source: &anthropicImageSource{
					Type:      "base64",
					MediaType: "image/jpeg",
					Data:      b64,
				}},
			},
		}},
	}

	resp, err := postJSON(buildURL(a.baseURL, "/v1/messages"), map[string]string{
		"x-api-key":         a.apiKey,
		"anthropic-version": "2023-06-01",
	}, reqBody)
	if err != nil {
		return "", err
	}
	if err := statusError(a.Name(), resp); err != nil {
		return "", err
	}

	return anthropicExtractText(resp.body)
}

func anthropicExtractText(body []byte) (string, error) {
	var gr anthropicResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		return "", fmt.Errorf("anthropic: parse response: %w", err)
	}

	if gr.StopReason != "" && gr.StopReason != "end_turn" {
		return "", fmt.Errorf("anthropic: incomplete response: %s", gr.StopReason)
	}

	// A model that thinks puts a thinking block, which has no text, first.
	for _, block := range gr.Content {
		if block.Text != "" {
			return block.Text, nil
		}
	}

	return "", fmt.Errorf("anthropic: empty response")
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicMessage struct {
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
}

type anthropicContentBlock struct {
	Type   string                `json:"type"`
	Text   string                `json:"text,omitempty"`
	Source *anthropicImageSource `json:"source,omitempty"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type anthropicResponse struct {
	Content    []anthropicResponseBlock `json:"content"`
	StopReason string                   `json:"stop_reason"`
}

type anthropicResponseBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}
