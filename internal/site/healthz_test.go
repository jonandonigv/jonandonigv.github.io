package site

import (
	"net/http"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("returns 200 with a simple body", func(t *testing.T) {
		rec := do(t, h, "GET", "/healthz", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != "ok" {
			t.Errorf("GET /healthz body = %q, want %q", got, "ok")
		}
	})
}
