package captcha

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

const dailyQuotaBody = `{"error":{"details":[{"violations":[
	{"quotaId":"GenerateRequestsPerDayPerProjectPerModel-FreeTier"}]}]}}`

// mockGemini refuses the key "bad" with status and body, answers every other
// key with a code, and records the keys in the order they arrive.
func mockGemini(t *testing.T, status int, body string) (string, *[]string) {
	t.Helper()
	var keys []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("x-goog-api-key")
		keys = append(keys, key)
		answer := `{"candidates":[{"content":{"parts":[{"text":"ab3xk"}]},"finishReason":"STOP"}]}`
		if key == "bad" {
			w.WriteHeader(status)
			answer = body
		}
		if _, err := fmt.Fprint(w, answer); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, &keys
}

// assertPoolSurvivesABadKey checks that one refused key costs one request, and
// that the pool skips it afterwards.
func assertPoolSurvivesABadKey(t *testing.T, status int, body string) {
	t.Helper()
	url, keys := mockGemini(t, status, body)
	solver := New(Config{BaseURL: url, APIKeys: []string{"bad", "good"}})

	for range 2 {
		code, err := solver.Solve([]byte("image"))
		if err != nil || code != "ab3xk" {
			t.Fatalf("Solve = %q, %v, want ab3xk", code, err)
		}
	}
	if want := []string{"bad", "good", "good"}; !slices.Equal(*keys, want) {
		t.Errorf("keys = %v, want %v", *keys, want)
	}
}

func TestPoolUsesTheNextKeyAfterARateLimit(t *testing.T) {
	assertPoolSurvivesABadKey(t, 429, dailyQuotaBody)
}

func TestPoolUsesTheNextKeyAfterAnAuthFailure(t *testing.T) {
	assertPoolSurvivesABadKey(t, 401, `{}`)
	assertPoolSurvivesABadKey(t, 403, `{}`)
}

func TestSolveFailsAtOnceWhenEveryKeyRests(t *testing.T) {
	for status, body := range map[int]string{429: dailyQuotaBody, 401: `{}`} {
		url, keys := mockGemini(t, status, body)

		code, err := solve(Config{BaseURL: url, APIKey: "bad"})
		if err == nil {
			t.Errorf("HTTP %d: Solve = %q, want an error", status, code)
		}
		if len(*keys) != 1 {
			t.Errorf("HTTP %d: requests = %d, want 1", status, len(*keys))
		}
	}
}
