package site

import (
	"fmt"
	"net/url"
	"strings"
)

// ValidateSiteURL validates the optional canonical base. An empty value means
// "derive the base from the request" and is always valid; anything else must
// be a bare absolute base — scheme://host[:port], with no path, query,
// fragment or trailing slash — because it is concatenated with request paths.
func ValidateSiteURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("SITE_URL %q is not a valid URL: %v", raw, err)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return fmt.Errorf("SITE_URL %q: must be absolute with an http or https scheme", raw)
	}
	if u.Host == "" {
		return fmt.Errorf("SITE_URL %q: missing host", raw)
	}
	if u.User != nil {
		return fmt.Errorf("SITE_URL %q: must not contain credentials", raw)
	}
	// Check the raw string too: a bare "?" or "#" parses to an empty query or
	// fragment but would still corrupt every concatenated path.
	if strings.Contains(raw, "?") {
		return fmt.Errorf("SITE_URL %q: must not include a query", raw)
	}
	if strings.Contains(raw, "#") {
		return fmt.Errorf("SITE_URL %q: must not include a fragment", raw)
	}
	if strings.HasSuffix(raw, "/") {
		return fmt.Errorf("SITE_URL %q: must not end with a trailing slash", raw)
	}
	if u.Path != "" {
		return fmt.Errorf("SITE_URL %q: must not include a path", raw)
	}
	return nil
}

// RenderConfig is the deployment configuration the site server needs at render
// time. It is injected once at construction so handlers never read process
// environment variables and tests can exercise deployment behaviour without
// mutating global state.
type RenderConfig struct {
	// SiteURL is the absolute canonical base (scheme://host[:port]) for every
	// absolute URL the site emits. When empty, the base is derived from the
	// request so preview deployments stay self-canonical.
	SiteURL string
	// Preview marks a preview deployment, which must stay out of search.
	Preview bool
	// Assets maps a /static-relative path (for example "css/custom.css") to its
	// content version hash, used to emit versioned asset URLs.
	Assets map[string]string
}
