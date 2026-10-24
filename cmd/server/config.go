package main

import "github.com/jonandonigv/portfolio-site/internal/site"

// newRenderConfig maps process environment values to the render configuration
// the site server consumes. It validates the configured base so an invalid
// value fails startup instead of emitting broken canonical URLs.
func newRenderConfig(siteURL, vercelEnv string, assets map[string]string) (site.RenderConfig, error) {
	if err := site.ValidateSiteURL(siteURL); err != nil {
		return site.RenderConfig{}, err
	}
	return site.RenderConfig{
		SiteURL: siteURL,
		Preview: vercelEnv == "preview",
		Assets:  assets,
	}, nil
}
