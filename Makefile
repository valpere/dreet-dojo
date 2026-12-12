.PHONY: check docs-check go-check

# Pre-merge gate (auto-detected by /fix-review).
check: docs-check go-check

docs-check:
	tumanomir check docs/

# Explicit paths: tmp/ may hold stray .go files.
GO_PKGS = ./cmd/... ./internal/...

go-check:
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
	go vet $(GO_PKGS)
	go test -race $(GO_PKGS)
