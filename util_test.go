package captcha

import "testing"

func TestExtractCodeRejectsARefusal(t *testing.T) {
	for _, text := range []string{
		"I can't",
		"I can’t",
		"I cannot",
		"Sorry",
		"No text",
		"I cannot read this image",
		"I'm unable to read this CAPTCHA.",
		`Sorry, the image is too "blurry" to read`,
	} {
		if code, err := extractCode(text); err == nil {
			t.Errorf("extractCode(%q) = %q, want an error", text, code)
		}
	}
}

func TestExtractCodeAcceptsAnAnswer(t *testing.T) {
	for text, want := range map[string]string{
		"GPNTU":                                "gpntu",
		"7m2Kf":                                "7m2kf",
		"a b 3 x k":                            "ab3xk",
		"GPN TU":                               "gpntu",
		`The text says "ab3xk"`:                "ab3xk",
		"The code is **GPNTU**":                "gpntu",
		"CAPTCHA: ab3xk":                       "ab3xk",
		"The characters are abxkq":             "abxkq",
		"I can't be certain, but I see ab3xk.": "ab3xk",
	} {
		if code, err := extractCode(text); err != nil || code != want {
			t.Errorf("extractCode(%q) = %q, %v, want %q", text, code, err, want)
		}
	}
}
