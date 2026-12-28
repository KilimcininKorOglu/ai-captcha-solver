package captcha

import (
	"slices"
	"testing"
)

// Google shut these models down or reroutes them to another model:
// https://aistudio.google.com/docs/deprecations
func TestActiveModelsLeavesOutRetiredModels(t *testing.T) {
	retired := []string{"gemini-2.5-flash", "gemini-2.5-pro", "gemini-3.1-flash-lite-preview"}
	for _, model := range ActiveModels() {
		if slices.Contains(retired, model.ID) {
			t.Errorf("%s is listed as active", model.ID)
		}
	}
}
