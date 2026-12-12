.PHONY: check docs-check go-check web web-check

# Pre-merge gate (auto-detected by /fix-review).
check: docs-check web-check go-check

docs-check:
	tumanomir check docs/

# Explicit paths: tmp/ may hold stray .go files.
GO_PKGS = ./cmd/... ./internal/...

go-check:
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
	go vet $(GO_PKGS)
	go test -race $(GO_PKGS)

web/node_modules: web/package-lock.json
	npm --prefix web ci --no-audit --no-fund
	@touch $@

web-check: web/node_modules
	npm --prefix web test
	npm --prefix web run build

# Build the frontend into the directory that internal/web embeds.
web: web/node_modules
	npm --prefix web run build
	find internal/web/dist -mindepth 1 ! -name .gitkeep -delete
	cp -r web/dist/. internal/web/dist/
