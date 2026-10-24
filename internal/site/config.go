package site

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
