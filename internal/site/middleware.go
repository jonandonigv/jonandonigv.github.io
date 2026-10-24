package site

import (
	"io"
	"log"
	"net/http"
	"time"
)

// Portable, stdlib-only middleware applied to every response regardless of
// host — no third-party logging or security packages.

// securityHeaders are set on every response, including errors and static
// assets. The script-src allows only self-hosted JS (htmx); the site
// deliberately ships no inline scripts. 'unsafe-inline' stays allowed for
// styles so markdown authors can embed inline styling without review.
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; "+
				"script-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// withPreviewNoIndex keeps preview deployments out of search results. It is
// installed only when the deployment identifies itself as a preview, and it
// applies site-wide so assets, feeds and 404s are covered too.
func withPreviewNoIndex(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex")
		next.ServeHTTP(w, r)
	})
}

// statusWriter records the status code the wrapped handler wrote, so the
// request log can report it without changing handler behavior.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// RequestLog writes one line per request: method, path, query, status and
// duration. out is injected (log.Writer() in production) so operators control
// where logs land and tests can assert on the output.
func RequestLog(out io.Writer, next http.Handler) http.Handler {
	logger := log.New(out, "", log.LstdFlags)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w}
		start := time.Now()
		// Log in a defer: it also runs when the handler panics, and the
		// panic still unwinds to net/http's own recovery.
		defer func() {
			status := sw.status
			if status == 0 {
				// The handler crashed before writing any status or body;
				// net/http's recovery then answers 500 on its behalf.
				status = http.StatusInternalServerError
			}
			logger.Printf(
				"method=%s path=%s query=%q status=%d duration=%s",
				r.Method, r.URL.Path, r.URL.RawQuery, status, time.Since(start))
		}()
		next.ServeHTTP(sw, r)
	})
}
