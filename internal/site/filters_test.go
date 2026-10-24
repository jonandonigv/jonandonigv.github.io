package site

import (
	"regexp"
	"strings"
	"testing"
)

var (
	statusP                   = regexp.MustCompile(`(?s)<p id="blog-status"[^>]*>(.*?)</p>`)
	autofocusRE               = regexp.MustCompile(`autofocus`)
	currentChipRE             = regexp.MustCompile(`aria-current="true"`)
	filterGroupRE             = regexp.MustCompile(`<div id="blog-filters" class="filters" role="group" aria-label="Filter posts by type">`)
	allPostsChipRE            = regexp.MustCompile(`<a href="/blog"[^>]*>All posts</a>`)
	typeChipRE                = regexp.MustCompile(`<a href="/blog\?type=(deepdive|essay|project|now)"[^>]*>`)
	blogContentWrapperStartRE = regexp.MustCompile(`<div id="blog-content">`)
	blogContentWrapperEndRE   = regexp.MustCompile(`</main>`)
	blogStatusOutOfBandRE     = regexp.MustCompile(`<p id="blog-status"[^>]*hx-swap-oob="true"`)
	blogStatusFullPageOnlyRE  = regexp.MustCompile(`<p id="blog-status" role="status" class="sr-only">`)
)

// blogContent returns the single #blog-content wrapper from a full page or a
// fragment response, so both can be compared without the surrounding shell.
func blogContent(t *testing.T, body string) string {
	t.Helper()
	start := blogContentWrapperStartRE.FindStringIndex(body)
	if start == nil {
		t.Fatal("response has no #blog-content wrapper")
	}
	rest := body[start[0]:]
	if end := blogContentWrapperEndRE.FindStringIndex(rest); end != nil {
		rest = rest[:end[0]]
	}
	closeAt := strings.LastIndex(rest, "</div>")
	if closeAt == -1 {
		t.Fatal("#blog-content wrapper is not closed")
	}
	return rest[:closeAt+len("</div>")]
}

func blogStatus(t *testing.T, body string) string {
	t.Helper()
	if got := len(statusP.FindAllString(body, -1)); got != 1 {
		t.Fatalf("status region count = %d, want exactly 1", got)
	}
	return strings.TrimSpace(statusP.FindStringSubmatch(body)[1])
}

func TestBlogFilterGroupContract(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, tc := range []struct {
		name     string
		target   string
		current  string
		filtered bool
	}{
		{"all posts", "/blog", "", false},
		{"essays", "/blog?type=essay", "essay", true},
		{"deepdives", "/blog?type=deepdive", "deepdive", true},
		{"projects", "/blog?type=project", "project", true},
		{"now", "/blog?type=now", "now", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, h, "GET", tc.target, nil)
			if rec.Code != 200 {
				t.Fatalf("GET %s = %d, want 200", tc.target, rec.Code)
			}
			body := rec.Body.String()

			if !filterGroupRE.MatchString(body) {
				t.Error("filter chips are not in a named role=group")
			}
			if !allPostsChipRE.MatchString(body) {
				t.Error("first chip must be the plain link labelled \"All posts\"")
			}
			if got := len(typeChipRE.FindAllString(body, -1)); got != 4 {
				t.Errorf("type chip count = %d, want 4", got)
			}
			if got := len(currentChipRE.FindAllString(body, -1)); got != 1 {
				t.Errorf("aria-current chip count = %d, want exactly 1", got)
			}

			currentHref := "/blog"
			if tc.filtered {
				currentHref = "/blog?type=" + tc.current
			}
			chip := regexp.MustCompile(`<a href="` + regexp.QuoteMeta(currentHref) + `"[^>]*aria-current="true"[^>]*>`).FindString(body)
			if chip == "" {
				t.Errorf("current chip is not %s", currentHref)
			}
			for _, want := range []string{
				`hx-get="` + currentHref + `"`,
				`hx-target="#blog-content"`,
				`hx-swap="outerHTML"`,
				`hx-push-url="true"`,
			} {
				if !strings.Contains(chip, want) {
					t.Errorf("current chip missing %s", want)
				}
			}
		})
	}
}

func TestBlogFiltersArePlainLinksWithoutJS(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())
	rec := do(t, h, "GET", "/blog", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /blog = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	group := body[strings.Index(body, `id="blog-filters"`):]
	if end := strings.Index(group, "</div>"); end != -1 {
		group = group[:end]
	}
	if strings.Contains(group, "<button") {
		t.Error("filters are buttons; without JavaScript they must be real links")
	}
	if got := strings.Count(group, "<a href="); got != 5 {
		t.Errorf("filter link count = %d, want 5 real links", got)
	}
}

func TestBlogFullPageAndFragmentParity(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	full := do(t, h, "GET", "/blog?type=essay", nil)
	frag := do(t, h, "GET", "/blog?type=essay", map[string]string{"HX-Request": "true"})
	if full.Code != 200 || frag.Code != 200 {
		t.Fatalf("GET /blog?type=essay = %d full / %d fragment, want 200", full.Code, frag.Code)
	}

	fullBody, fragBody := full.Body.String(), frag.Body.String()
	if strings.Contains(fragBody, `<!DOCTYPE html>`) {
		t.Error("expected a fragment response without the page shell")
	}
	if got, want := blogStatus(t, fragBody), blogStatus(t, fullBody); got != want {
		t.Errorf("fragment status = %q, want %q", got, want)
	}

	// The fragment carries the focus hint; everything else must match.
	normalised := strings.ReplaceAll(blogContent(t, fragBody), " autofocus", "")
	if got, want := normalised, blogContent(t, fullBody); got != want {
		t.Errorf("fragment #blog-content differs from the full page\n--- fragment ---\n%s\n--- full page ---\n%s", got, want)
	}
	if got := strings.Count(fragBody, `id="blog-content"`); got != 1 {
		t.Errorf("#blog-content count in fragment = %d, want exactly 1", got)
	}
	if got := strings.Count(fullBody, `id="blog-content"`); got != 1 {
		t.Errorf("#blog-content count in full page = %d, want exactly 1", got)
	}
}

func TestActiveChipAutofocusOnlyInFragment(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	for _, tc := range []struct {
		name   string
		target string
		href   string
	}{
		{"all posts", "/blog", "/blog"},
		{"essay filter", "/blog?type=essay", "/blog?type=essay"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			full := do(t, h, "GET", tc.target, nil)
			if got := len(autofocusRE.FindAllString(full.Body.String(), -1)); got != 0 {
				t.Errorf("full page emits %d autofocus attributes, want 0", got)
			}

			frag := do(t, h, "GET", tc.target, map[string]string{"HX-Request": "true"})
			body := frag.Body.String()
			if got := len(autofocusRE.FindAllString(body, -1)); got != 1 {
				t.Fatalf("fragment emits %d autofocus attributes, want 1 on the active chip", got)
			}
			chip := regexp.MustCompile(`<a href="` + regexp.QuoteMeta(tc.href) + `"[^>]*>`).FindString(body)
			if !strings.Contains(chip, "autofocus") {
				t.Errorf("active chip %s does not carry autofocus: %s", tc.href, chip)
			}
			if strings.Count(body, `aria-current="true"`) != 1 {
				t.Error("fragment must mark exactly one current chip")
			}
		})
	}
}

func TestBlogStatusRegion(t *testing.T) {
	h := testServer(t, defaultBlogFiles(), defaultProjects())

	t.Run("full page carries a persistent status outside the swapped wrapper", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog", nil)
		body := rec.Body.String()
		if !blogStatusFullPageOnlyRE.MatchString(body) {
			t.Error("full page missing <p id=blog-status role=status class=sr-only>")
		}
		if got := blogStatus(t, body); got != "Showing 6 posts" {
			t.Errorf("status = %q, want %q", got, "Showing 6 posts")
		}
		statusIdx := strings.Index(body, `id="blog-status"`)
		wrapperIdx := strings.Index(body, `id="blog-content"`)
		if statusIdx == -1 || wrapperIdx == -1 || statusIdx > wrapperIdx {
			t.Error("status region must exist outside and before #blog-content so it is never swapped away")
		}
	})

	t.Run("fragment updates the status out of band", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=essay", map[string]string{"HX-Request": "true"})
		body := rec.Body.String()
		if !blogStatusOutOfBandRE.MatchString(body) {
			t.Error("fragment status region missing hx-swap-oob=\"true\"")
		}
		if got := blogStatus(t, body); got != "Showing 1 posts" {
			t.Errorf("fragment status = %q, want %q", got, "Showing 1 posts")
		}
		if strings.Contains(blogContent(t, body), `id="blog-status"`) {
			t.Error("status region is inside the swapped #blog-content wrapper")
		}
	})

	t.Run("count follows the active filter", func(t *testing.T) {
		rec := do(t, h, "GET", "/blog?type=now", nil)
		if got := blogStatus(t, rec.Body.String()); got != "Showing 2 posts" {
			t.Errorf("status = %q, want %q", got, "Showing 2 posts")
		}
	})
}
