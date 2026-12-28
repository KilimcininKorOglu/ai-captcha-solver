package captcha

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// mockAPI answers every request with handle and records the decoded bodies.
func mockAPI(t *testing.T, handle func(req map[string]any) (int, string)) (string, *[]map[string]any) {
	t.Helper()
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		requests = append(requests, body)
		status, answer := handle(body)
		w.WriteHeader(status)
		if _, err := fmt.Fprint(w, answer); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, &requests
}

func solve(cfg Config) (string, error) {
	return New(cfg).Solve([]byte("image"))
}

// Current Claude models think by default, so the Messages API puts a thinking
// block with empty text before the text block.
func TestAnthropicReadsTheTextAfterAThinkingBlock(t *testing.T) {
	url, _ := mockAPI(t, func(map[string]any) (int, string) {
		return 200, `{"stop_reason":"end_turn","content":[
			{"type":"thinking","thinking":"","signature":"sig"},
			{"type":"text","text":"ab3xk"}]}`
	})

	code, err := solve(Config{Provider: "anthropic", BaseURL: url, APIKey: "k", Model: "m", MaxRetries: 1})
	if err != nil || code != "ab3xk" {
		t.Fatalf("Solve = %q, %v, want ab3xk", code, err)
	}
}

func TestAnthropicWithoutATextBlockIsAnError(t *testing.T) {
	url, _ := mockAPI(t, func(map[string]any) (int, string) {
		return 200, `{"stop_reason":"end_turn","content":[{"type":"thinking","thinking":"abcde"}]}`
	})

	code, err := solve(Config{Provider: "anthropic", BaseURL: url, APIKey: "k", Model: "m", MaxRetries: 1})
	if err == nil {
		t.Fatalf("Solve = %q, want an error", code)
	}
}

func TestAuthFailureStopsAtOnce(t *testing.T) {
	for _, provider := range []string{"openai", "anthropic"} {
		url, requests := mockAPI(t, func(map[string]any) (int, string) { return 401, `{}` })

		_, err := solve(Config{Provider: provider, BaseURL: url, APIKey: "k", Model: "m"})
		if _, ok := errors.AsType[*AuthError](err); !ok {
			t.Errorf("%s: err = %v, want AuthError", provider, err)
		}
		if len(*requests) != 1 {
			t.Errorf("%s: requests = %d, want 1", provider, len(*requests))
		}
	}
}
