.PHONY: all test test-race vet lint vuln fmt doc-check

GOVULNCHECK_VERSION := v1.11.0

all: vet lint test

lint:
	golangci-lint run

# Scan with the exact Go version of go.mod. A newer toolchain hides the standard
# library vulnerabilities that users of that version get.
vuln:
	GOTOOLCHAIN=go$$(awk '/^go /{print $$2}' go.mod) go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

test:
	go test -count=1 ./...

test-race:
	go test -count=1 -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

doc-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "not gofmt-clean:"; echo "$$out"; exit 1; fi
	@echo "doc-check: all source canonically formatted"
