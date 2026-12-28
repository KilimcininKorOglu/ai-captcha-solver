# Changelog

All notable changes to this project are documented in this file.

## [1.4.0] - 2026-12-28

### Changed

- Go 1.26.12 or later is required. With Go 1.26.1 the library reached 27 known vulnerabilities of the standard library.
- `Validate` reports a missing model as `openai: Model is required`. The old text was `Model is required for openai provider`.
- `Models` marks `gemini-2.5-flash`, `gemini-2.5-pro` and `gemini-3.1-flash-lite-preview` as deprecated, because Google retired them. The daily limit of `gemini-2.5-flash-lite` is now 20 requests.
- Both README files are rewritten: a complete example, current model names, an error table and the new address of the free provider.
- The repository contains the MIT license text.
- The provider calls and the retry loop are split into smaller functions, and the code uses the idioms of Go 1.26.
- CI formats, lints and tests each push and scans daily for known vulnerabilities. A second workflow deletes old artifacts and caches.

### Fixed

- Gemini: when a key is refused or reaches its limit, the same `Solve` call continues at once with a free key. It waits only when all keys rest.
- Gemini: the retry delay that the API sends is held between 1 and 60 seconds.
- Gemini: an error response that is not JSON no longer gives an empty error message.
- OpenAI: models that reject `max_tokens` or `temperature` work. The request is sent again with `max_completion_tokens`.
- Anthropic: the answer is read when the model puts a thinking block before the text.
- A refusal of the model, such as `I can't`, is no longer returned as the code.
