package captcha

import (
	"strings"
	"testing"
)

const openaiAnswer = `{"choices":[{"finish_reason":"stop","message":{"content":"ab3xk"}}]}`

// reasoningModel rejects max_tokens and a custom temperature, one per answer,
// as the OpenAI Chat Completions reference describes for reasoning models.
func reasoningModel(req map[string]any) (int, string) {
	if _, ok := req["max_tokens"]; ok {
		return 400, `{"error":{"message":"Unsupported parameter: 'max_tokens' is not supported with this model. Use 'max_completion_tokens' instead.","param":"max_tokens"}}`
	}
	if _, ok := req["temperature"]; ok {
		return 400, `{"error":{"message":"Unsupported value: 'temperature' does not support 0 with this model.","param":"temperature"}}`
	}
	return 200, openaiAnswer
}

func TestOpenAIWorksWithAModelThatRejectsTheOlderFields(t *testing.T) {
	url, requests := mockAPI(t, reasoningModel)
	solver := New(Config{Provider: "openai", BaseURL: url, APIKey: "k", Model: "m", MaxRetries: 1})

	for range 2 {
		code, err := solver.Solve([]byte("image"))
		if err != nil || code != "ab3xk" {
			t.Fatalf("Solve = %q, %v, want ab3xk", code, err)
		}
	}

	// One rejected request, then the solver keeps the accepted form.
	if len(*requests) != 3 {
		t.Fatalf("requests = %d, want 3", len(*requests))
	}
	if got := (*requests)[2]["max_completion_tokens"]; got != float64(defaultMaxTokens) {
		t.Errorf("max_completion_tokens = %v, want %d", got, defaultMaxTokens)
	}
}

// OpenAI-compatible servers may know only the older fields, so the first
// request has to stay in that form.
func TestOpenAIKeepsTheOlderFieldsWhenTheServerAcceptsThem(t *testing.T) {
	url, requests := mockAPI(t, func(map[string]any) (int, string) { return 200, openaiAnswer })

	if _, err := solve(Config{Provider: "openai", BaseURL: url, APIKey: "k", Model: "m"}); err != nil {
		t.Fatal(err)
	}

	req := (*requests)[0]
	if req["max_tokens"] != float64(defaultMaxTokens) || req["temperature"] != float64(0) {
		t.Errorf("max_tokens = %v, temperature = %v", req["max_tokens"], req["temperature"])
	}
	if _, ok := req["max_completion_tokens"]; ok {
		t.Error("max_completion_tokens is sent to a server that accepts max_tokens")
	}
}

// A refused request that names no field is reported, and the solver keeps the
// older form for the next request.
func TestOpenAIDoesNotResendAnUnrelatedBadRequest(t *testing.T) {
	url, requests := mockAPI(t, func(map[string]any) (int, string) {
		return 400, `{"error":{"message":"Invalid image."}}`
	})
	solver := New(Config{Provider: "openai", BaseURL: url, APIKey: "k", Model: "m", MaxRetries: 1})

	for range 2 {
		_, err := solver.Solve([]byte("image"))
		if err == nil || !strings.Contains(err.Error(), "Invalid image.") {
			t.Fatalf("err = %v, want the API message", err)
		}
	}

	if len(*requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(*requests))
	}
	if _, ok := (*requests)[1]["max_tokens"]; !ok {
		t.Error("the refusal changed the form of the next request")
	}
}
