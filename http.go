package captcha

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// maxResponseBytes bounds how much of a provider response is read.
const maxResponseBytes = 1 << 20

// apiResponse is the part of an HTTP response the providers use.
type apiResponse struct {
	statusCode int
	retryAfter string
	body       []byte
}

// apiErrorResponse is the error body that the OpenAI and Anthropic APIs share.
type apiErrorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// postJSON sends payload to url as JSON with the given extra headers.
func postJSON(url string, headers map[string]string, payload any) (*apiResponse, error) {
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request: %w", err)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err := errors.Join(err, resp.Body.Close()); err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return &apiResponse{
		statusCode: resp.StatusCode,
		retryAfter: resp.Header.Get("Retry-After"),
		body:       body,
	}, nil
}

// statusError maps a response status to the error that Solve acts on, and
// returns nil for HTTP 200.
func statusError(provider string, resp *apiResponse) error {
	switch resp.statusCode {
	case http.StatusOK:
		return nil
	case http.StatusTooManyRequests:
		wait := parseRetryAfter(resp.retryAfter, rpmWindow)
		log.Printf("captcha solver [%s]: rate limited, waiting %v", provider, wait.Round(time.Second))
		return &RateLimitError{Wait: wait, Message: provider + ": rate limited"}
	case http.StatusUnauthorized, http.StatusForbidden:
		return &AuthError{Message: fmt.Sprintf("%s: auth failed (HTTP %d)", provider, resp.statusCode)}
	default:
		return fmt.Errorf("%s: HTTP %d - %s", provider, resp.statusCode, truncate(apiErrorMessage(resp.body), 100))
	}
}

// apiErrorMessage returns the message of an error body.
func apiErrorMessage(body []byte) string {
	var er apiErrorResponse
	if err := json.Unmarshal(body, &er); err != nil {
		return "error body is not JSON"
	}
	return er.Error.Message
}
