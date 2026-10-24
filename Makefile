# Local authoring loop (SPEC.md §6). Content is parsed once at startup, so a
# markdown/frontmatter/project edit needs a restart; dev mode re-parses
# templates and serves CSS, JS and images from disk on every request.

.PHONY: dev test check

# Serve the site with drafts visible at :8080.
dev:
	DEV=true PREVIEW_DRAFTS=true go run ./cmd/server

test:
	go test ./...

# The gate: tests, static analysis, and formatting must all be clean.
check: test
	go vet ./...
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
