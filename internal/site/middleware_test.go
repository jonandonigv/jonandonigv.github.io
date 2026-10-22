package site

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLog(t *testing.T) {
	var buf bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	h := RequestLog(&buf, next)

	do(t, h, "GET", "/blog?type=now&page=2", nil)

	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatal("requestLog wrote nothing")
	}
	for _, want := range []string{
		"method=GET",
		"path=/blog",
		"query=\"type=now&page=2\"",
		"status=418",
		"duration=",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("log line %q missing %q", line, want)
		}
	}
}

func TestRequestLogHandlerPanics(t *testing.T) {
	var buf bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	h := RequestLog(&buf, next)

	// Panic must travel on to net/http's own recovery (which turns it into
	// a 500 for the client), but the request must still be logged — as 500,
	// since the handler crashed before writing a status.
	func() {
		defer func() { recover() }()
		h.ServeHTTP(nil, httptest.NewRequest("GET", "/x", nil))
	}()

	for _, want := range []string{"method=GET", "path=/x", "status=500"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log line %q missing %q", buf.String(), want)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())
	headers := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'",
	}
	for name, target := range map[string]string{
		"page":       "/",
		"unknown":    "/no/such/path",
		"static":     "/static/css/custom.css",
		"health":     "/healthz",
		"bad filter": "/blog?type=nope",
	} {
		t.Run(name, func(t *testing.T) {
			rec := do(t, h, "GET", target, nil)
			for k, want := range headers {
				if got := rec.Header().Get(k); got != want {
					t.Errorf("%s header = %q, want %q", k, got, want)
				}
			}
		})
	}
}
