package captcha

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// refusalPhrases mark an answer in which the model says that it did not read the
// image.
var refusalPhrases = []string{
	"can't", "cannot", "can not", "couldn't", "could not", "unable", "not able",
	"sorry", "no text", "unreadable", "illegible",
}

func isRefusal(text string) bool {
	text = strings.ReplaceAll(strings.ToLower(text), "’", "'")
	for _, phrase := range refusalPhrases {
		if strings.Contains(text, phrase) {
			return true
		}
	}
	return false
}

// lastCode returns the last word of text that is a valid code and that accept
// allows.
func lastCode(text string, accept func(code string) bool) (string, bool) {
	words := strings.Fields(text)
	for i := len(words) - 1; i >= 0; i-- {
		if clean := cleanAlphaNum(words[i]); isValidCode(clean) && accept(clean) {
			return clean, true
		}
	}
	return "", false
}

func hasDigit(code string) bool { return strings.ContainsAny(code, "0123456789") }

func extractCode(text string) (string, error) {
	text = strings.TrimSpace(text)

	code, ok := "", false
	if isRefusal(text) {
		// Any plain word of a refusal has the length of a code. Only a word
		// with a digit shows that the model still names one.
		code, ok = lastCode(text, hasDigit)
	} else {
		code, ok = findCode(text)
	}
	if ok {
		return code, nil
	}

	full := cleanAlphaNum(text)
	return "", fmt.Errorf("invalid output: %q -> %q (%d chars)", truncate(text, 80), full, len(full))
}

// findCode looks for the code in the whole text, then in quotes, then in the
// single words.
func findCode(text string) (string, bool) {
	if clean := cleanAlphaNum(text); isValidCode(clean) {
		return clean, true
	}

	for _, pat := range []string{`"`, `'`, "`", "**"} {
		if i := strings.Index(text, pat); i >= 0 {
			rest := text[i+len(pat):]
			if j := strings.Index(rest, pat); j > 0 {
				if clean := cleanAlphaNum(rest[:j]); isValidCode(clean) {
					return clean, true
				}
			}
		}
	}

	return lastCode(text, func(string) bool { return true })
}

func cleanAlphaNum(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isValidCode(s string) bool {
	return len(s) >= 4 && len(s) <= 8
}

func parseRetryAfter(header string, fallback time.Duration) time.Duration {
	if header == "" {
		return fallback
	}
	if seconds, err := strconv.Atoi(header); err == nil {
		if seconds <= 0 || seconds > int(fallback.Seconds()) {
			seconds = int(fallback.Seconds())
		}
		return time.Duration(seconds) * time.Second
	}
	if t, err := time.Parse(time.RFC1123, header); err == nil {
		if wait := time.Until(t); wait > 0 {
			if wait > fallback {
				return fallback
			}
			return wait
		}
	}
	return fallback
}

func maskKey(key string) string {
	if len(key) < 12 {
		return "***"
	}
	return key[:8] + "..." + key[len(key)-4:]
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func buildURL(base, path string) string {
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, path) {
		return base
	}
	return base + path
}

func sanitizeKeyFromMessage(msg string) string {
	i := strings.Index(msg, "AIzaSy")
	if i == -1 {
		return msg
	}
	end := i
	for end < len(msg) && msg[end] != '\'' && msg[end] != '"' && msg[end] != ' ' && msg[end] != '.' {
		end++
	}
	if end-i > 10 {
		return msg[:i] + maskKey(msg[i:end]) + msg[end:]
	}
	return msg
}
