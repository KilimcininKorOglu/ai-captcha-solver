# ai-captcha-solver

[Türkçe](README.tr.md)

A Go library that reads the text of image CAPTCHAs with vision-capable AI models. It supports the Gemini, OpenAI and Anthropic APIs, and any server that is compatible with them. It uses only the Go standard library.

## Installation

```bash
go get github.com/KilimcininKorOglu/ai-captcha-solver
```

Requires Go 1.26.12 or later. The package name is `captcha`.

## Quick Start

```go
package main

import (
	"fmt"
	"log"
	"os"

	captcha "github.com/KilimcininKorOglu/ai-captcha-solver"
)

func main() {
	image, err := os.ReadFile("captcha.jpg")
	if err != nil {
		log.Fatal(err)
	}

	cfg := captcha.Config{APIKey: os.Getenv("GEMINI_API_KEY")}
	if err := captcha.Validate(cfg); err != nil {
		log.Fatal(err)
	}

	code, err := captcha.New(cfg).Solve(image)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(code)
}
```

`Solve` returns the code in lowercase letters and digits. Use JPEG images, because the library labels every image as `image/jpeg`.

Create one solver and reuse it. It is safe for concurrent use from multiple goroutines.

## Providers

| Provider    | Default base URL                                   | Default model           | Key pool | Get an API key                                              |
|-------------|----------------------------------------------------|-------------------------|----------|-------------------------------------------------------------|
| `gemini`    | `https://generativelanguage.googleapis.com/v1beta` | `gemini-2.5-flash-lite` | Yes      | [Google AI Studio](https://aistudio.google.com/app/apikey)  |
| `openai`    | `https://api.openai.com`                           | None, required          | No       | [OpenAI Platform](https://platform.openai.com/api-keys)     |
| `anthropic` | `https://api.anthropic.com`                        | None, required          | No       | [Claude Console](https://platform.claude.com/settings/keys) |

The model must accept image input.

### OpenAI

```go
solver := captcha.New(captcha.Config{
	Provider: "openai",
	APIKey:   os.Getenv("OPENAI_API_KEY"),
	Model:    "gpt-6-luna",
})
```

The first request uses `max_tokens` and `temperature: 0`. If the model rejects these fields, the solver sends the request again with `max_completion_tokens` and without `temperature`, and keeps that form for later requests.

### Anthropic

```go
solver := captcha.New(captcha.Config{
	Provider: "anthropic",
	APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
	Model:    "claude-haiku-5-5",
})
```

### Compatible Servers and Proxies

Set `BaseURL` to use another server with the same API:

```go
solver := captcha.New(captcha.Config{
	Provider: "openai",
	BaseURL:  "https://my-proxy.example.com",
	APIKey:   os.Getenv("API_KEY"),
	Model:    "your-model-id",
})
```

| Provider    | Path added to `BaseURL`           |
|-------------|-----------------------------------|
| `gemini`    | `/models/<model>:generateContent` |
| `openai`    | `/v1/chat/completions`            |
| `anthropic` | `/v1/messages`                    |

A Gemini `BaseURL` must contain the version, for example `/v1beta`. For OpenAI and Anthropic, a `BaseURL` that already ends with the full path is used as it is.

### NVIDIA NIM Models (HermesTech)

[HermesTech](https://nvidia.hermestech.uk) serves NVIDIA NIM models through the Anthropic Messages API. Sign up on the page with an email address to get an access key.

```go
solver := captcha.New(captcha.Config{
	Provider: "anthropic",
	BaseURL:  "https://nvidia.hermestech.uk",
	APIKey:   os.Getenv("HERMESTECH_API_KEY"),
	Model:    "your-vision-model-id",
})
```

The [model list](https://nvidia.hermestech.uk/v1/models) shows the models the server offers now. Choose one that accepts images.

## Configuration

| Field        | Type       | Default                 | Description                                                    |
|--------------|------------|-------------------------|----------------------------------------------------------------|
| `Provider`   | `string`   | `gemini`                | `gemini`, `openai` or `anthropic`                              |
| `BaseURL`    | `string`   | Provider default        | Address of a compatible server or a proxy                      |
| `APIKey`     | `string`   |                         | Single API key                                                 |
| `APIKeys`    | `[]string` |                         | Key pool, Gemini only. Takes priority over `APIKey`            |
| `Model`      | `string`   | `gemini-2.5-flash-lite` | Model ID. Required for OpenAI and Anthropic                    |
| `Prompt`     | `string`   | Built-in CAPTCHA prompt | Instruction sent with the image                                |
| `MaxRetries` | `int`      | `5`                     | Maximum number of attempts. A rate limit does not count as one |

`captcha.Validate(cfg)` returns an error in these cases:

- There is no API key.
- `APIKeys` is set for a provider other than Gemini.
- `Model` is empty for OpenAI or Anthropic.

Call it before `New`. `New` panics when the provider is unknown or a required model is missing.

## Key Pool (Gemini Only)

```go
solver := captcha.New(captcha.Config{
	APIKeys: []string{
		os.Getenv("GEMINI_KEY_1"),
		os.Getenv("GEMINI_KEY_2"),
	},
})
```

The solver uses the keys in turn and skips a key that is resting. Google applies [rate limits](https://aistudio.google.com/docs/rate-limits) per project, not per API key, so use keys from different projects. In September 2026 the free tier of `gemini-2.5-flash-lite` allowed 20 requests per day per project.

## Errors and Retries

| Event                                         | Gemini                                                               | OpenAI and Anthropic                     |
|-----------------------------------------------|----------------------------------------------------------------------|------------------------------------------|
| HTTP 429, daily quota                         | The key rests until midnight Pacific time. `Solve` uses the next key | Same as any other HTTP 429               |
| Any other HTTP 429                            | The key rests for the time the API gives. `Solve` uses the next key  | `Solve` waits, then tries again          |
| HTTP 401 or 403                               | The key rests for 24 hours. `Solve` uses the next key                | `Solve` returns an `AuthError` at once   |
| Other HTTP error, network error, invalid code | Counts as an attempt, up to `MaxRetries`                             | Counts as an attempt, up to `MaxRetries` |

- When all Gemini keys rest, `Solve` waits for the first key that becomes free. A single key works the same way.
- The wait time comes from the `RetryInfo` detail (Gemini) or the `Retry-After` header, up to 60 seconds. Without them it is 60 seconds.
- The daily reset uses a fixed UTC-8 offset, so that it also works on systems without time zone data. During daylight saving time the key rests one hour longer than necessary.
- `Solve` starts no new attempt after 5 minutes, and returns an error at once when a wait would pass that limit. One request can take up to 30 seconds.

## How It Works

1. The library sends the image and the prompt to the model.
2. It converts the answer to lowercase and removes everything except letters and digits.
3. It accepts a result of 4 to 8 characters. If the model writes a longer text, it looks for the code in quotes and in single words.
4. If the model says in English that it cannot read the image, the answer counts as a failed attempt.

The library cannot tell a wrong code from a correct one. It also loses the case of the letters, so it does not fit case-sensitive CAPTCHAs.

## Development

```bash
make test        # run the tests
make test-race   # run the tests with the race detector
make lint        # requires golangci-lint
make fmt         # format the code
```

The tests use local mock servers and need no API key.

## License

[MIT](LICENSE)
