package main

import (
	"fmt"

	"github.com/jonandonigv/portfolio-site/internal/site"
)

// validateDraftPreview refuses to start when drafts are enabled on a
// production deployment. The platform reports its environment through
// VERCEL_ENV; enabling PREVIEW_DRAFTS there would expose unpublished work, so
// the conflict is fatal and names both variables.
func validateDraftPreview(previewDrafts bool, vercelEnv string) error {
	if previewDrafts && vercelEnv == "production" {
		return fmt.Errorf("PREVIEW_DRAFTS=true cannot be used with VERCEL_ENV=production: drafts must never be served in production")
	}
	return nil
}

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
