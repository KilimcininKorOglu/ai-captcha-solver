package captcha

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
)

const defaultOpenAIBaseURL = "https://api.openai.com"

type openaiProvider struct {
	apiKey  string
	baseURL string
	model   string

	// reasoningForm is set once the server has accepted only that form.
	reasoningForm atomic.Bool
}

func newOpenAIProvider(cfg Config) (*openaiProvider, error) {
	if cfg.Model == "" {
		return nil, fmt.Errorf("openai: Model is required")
	}

	base := cfg.BaseURL
	if base == "" {
		base = defaultOpenAIBaseURL
	}

	return &openaiProvider{
		apiKey:  cfg.APIKey,
		baseURL: base,
		model:   cfg.Model,
	}, nil
}

func (o *openaiProvider) Name() string { return "openai" }

func (o *openaiProvider) Call(imageData []byte, prompt string) (string, error) {
	b64 := base64.StdEncoding.EncodeToString(imageData)

	reqBody := openaiRequest{
		Model: o.model,
		Messages: []openaiMessage{{
			Role: "user",
			Content: []openaiContentPart{
				{Type: "text", Text: prompt},
				{Type: "image_url", ImageURL: &openaiImageURL{
					URL: "data:image/jpeg;base64," + b64,
				}},
			},
		}},
		MaxTokens:   defaultMaxTokens,
		Temperature: floatPtr(0),
	}

	resp, err := o.postAccepted(reqBody)
	if err != nil {
		return "", err
	}
	if err := statusError(o.Name(), resp); err != nil {
		return "", err
	}

	return openaiExtractText(resp.body)
}

// postAccepted sends the request in the form the server accepts. Reasoning
// models reject max_tokens and a custom temperature, while an OpenAI-compatible
// server may know only these older fields. So the older form goes first, and a
// rejection that names one of the fields sends the request again without them.
func (o *openaiProvider) postAccepted(reqBody openaiRequest) (*apiResponse, error) {
	if o.reasoningForm.Load() {
		return o.post(reqBody.inReasoningForm())
	}

	resp, err := o.post(reqBody)
	if err != nil || !rejectsOlderFields(resp) {
		return resp, err
	}

	resp, err = o.post(reqBody.inReasoningForm())
	if err == nil && resp.statusCode == http.StatusOK {
		o.reasoningForm.Store(true)
	}
	return resp, err
}

// rejectsOlderFields reports whether a bad request names max_tokens or
// temperature.
func rejectsOlderFields(resp *apiResponse) bool {
	if resp.statusCode != http.StatusBadRequest {
		return false
	}
	message := apiErrorMessage(resp.body)
	return strings.Contains(message, "max_tokens") || strings.Contains(message, "temperature")
}

func (o *openaiProvider) post(reqBody openaiRequest) (*apiResponse, error) {
	return postJSON(buildURL(o.baseURL, "/v1/chat/completions"), map[string]string{
		"Authorization": "Bearer " + o.apiKey,
	}, reqBody)
}

func openaiExtractText(body []byte) (string, error) {
	var gr openaiResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		return "", fmt.Errorf("openai: parse response: %w", err)
	}

	if len(gr.Choices) == 0 {
		return "", fmt.Errorf("openai: empty response")
	}

	choice := gr.Choices[0]
	if choice.FinishReason != "" && choice.FinishReason != "stop" {
		return "", fmt.Errorf("openai: incomplete response: %s", choice.FinishReason)
	}

	return choice.Message.Content, nil
}

type openaiRequest struct {
	Model               string          `json:"model"`
	Messages            []openaiMessage `json:"messages"`
	MaxTokens           int             `json:"max_tokens,omitempty"`
	MaxCompletionTokens int             `json:"max_completion_tokens,omitempty"`
	Temperature         *float64        `json:"temperature,omitempty"`
}

// inReasoningForm returns the request with the fields a reasoning model accepts.
func (r openaiRequest) inReasoningForm() openaiRequest {
	r.MaxCompletionTokens, r.MaxTokens = r.MaxTokens, 0
	r.Temperature = nil
	return r
}

type openaiMessage struct {
	Role    string              `json:"role"`
	Content []openaiContentPart `json:"content"`
}

type openaiContentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *openaiImageURL `json:"image_url,omitempty"`
}

type openaiImageURL struct {
	URL string `json:"url"`
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
}

type openaiChoice struct {
	Message      openaiMessageResponse `json:"message"`
	FinishReason string                `json:"finish_reason"`
}

type openaiMessageResponse struct {
	Content string `json:"content"`
}

func floatPtr(f float64) *float64 { return &f }
