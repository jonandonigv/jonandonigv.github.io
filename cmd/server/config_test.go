package main

import (
	"strings"
	"testing"
)

// The entrypoint's only job is mapping environment values onto RenderConfig;
// that mapping is what makes VERCEL_ENV=preview emit the noindex header.
func TestNewRenderConfig(t *testing.T) {
	assets := map[string]string{"css/custom.css": "abc12345"}

	cases := []struct {
		name        string
		siteURL     string
		vercelEnv   string
		wantPreview bool
	}{
		{"production", "https://portfolio.example", "production", false},
		{"preview", "https://preview.example", "preview", true},
		{"unset platform env", "", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := newRenderConfig(tc.siteURL, tc.vercelEnv, assets)
			if err != nil {
				t.Fatalf("newRenderConfig() error = %v", err)
			}
			if cfg.SiteURL != tc.siteURL {
				t.Errorf("SiteURL = %q, want %q", cfg.SiteURL, tc.siteURL)
			}
			if cfg.Preview != tc.wantPreview {
				t.Errorf("Preview = %v, want %v", cfg.Preview, tc.wantPreview)
			}
			if cfg.Assets["css/custom.css"] != "abc12345" {
				t.Errorf("Assets not carried through: %v", cfg.Assets)
			}
		})
	}

	t.Run("invalid site URL is rejected", func(t *testing.T) {
		if _, err := newRenderConfig("https://portfolio.example/", "production", nil); err == nil {
			t.Fatal("newRenderConfig(invalid SITE_URL) error = nil, want error")
		}
	})
}

// Drafts are a preview-only state. The platform tells us it is serving
// production through VERCEL_ENV; combining that with PREVIEW_DRAFTS is a
// misconfiguration that must stop startup rather than leak drafts.
func TestValidateDraftPreview(t *testing.T) {
	cases := []struct {
		name          string
		previewDrafts bool
		vercelEnv     string
		wantErr       bool
	}{
		{"drafts off in production", false, "production", false},
		{"drafts on in preview", true, "preview", false},
		{"drafts on locally", true, "", false},
		{"drafts off in preview", false, "preview", false},
		{"drafts on in production", true, "production", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDraftPreview(tc.previewDrafts, tc.vercelEnv)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateDraftPreview(%v, %q) error = %v, wantErr %v",
					tc.previewDrafts, tc.vercelEnv, err, tc.wantErr)
			}
			if err == nil {
				return
			}
			for _, want := range []string{"PREVIEW_DRAFTS", "production"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want it to mention %q", err, want)
				}
			}
		})
	}
}
