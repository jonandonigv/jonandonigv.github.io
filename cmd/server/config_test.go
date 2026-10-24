package main

import "testing"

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
