package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// folderTypes maps blog subdirectories to the post type they contain.
var folderTypes = map[string]Type{
	"deepdives": TypeDeepDive,
	"essays":    TypeEssay,
	"projects":  TypeProject,
	"now":       TypeNow,
}

// Index is the in-memory store of all parsed posts.
type Index struct {
	posts  []Post            // published, sorted by date, newest first
	corpus []Post            // every parsed post, including drafts, for cross-validation
	byKey  map[string]Post   // "type/slug" -> post
	series map[string][]Post // series name -> parts ordered by seriesPart
	latest *Post             // newest NOW post
}

// LoadOptions controls an index build. The default is the production view:
// drafts are validated but excluded from the index.
type LoadOptions struct {
	// IncludeDrafts adds draft posts to the index so preview deployments can
	// list them and serve them at their direct URL. It never affects
	// validation or the crawler surfaces (feed and sitemap).
	IncludeDrafts bool
}

// Load walks blogs/ under root, parses every markdown post and builds the
// in-memory index. Invalid content is fatal: every broken file is collected
// and reported in one error, each naming its content-relative path and field.
func Load(root fs.FS, opts LoadOptions) (*Index, error) {
	idx := &Index{
		byKey:  make(map[string]Post),
		series: make(map[string][]Post),
	}

	// Uniqueness is checked for every parsed post, including drafts, so a
	// draft cannot hide a duplicate that would surface when previews enable
	// drafts. The indexes below hold every post the load options include.
	seenSlugs := make(map[string]string)
	seenParts := make(map[string]map[int]string)
	seenSeriesProjects := make(map[string]seriesProject)

	var errs []error
	walkErr := fs.WalkDir(root, "blogs", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			return nil
		}
		if d.IsDir() {
			if p == "blogs" {
				return nil
			}
			if _, ok := folderTypes[d.Name()]; !ok {
				errs = append(errs, fmt.Errorf("%s: unknown content directory", p))
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		folder := path.Base(path.Dir(p))
		wantType, ok := folderTypes[folder]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: post is not inside a known content directory", p))
			return nil
		}

		data, err := fs.ReadFile(root, p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: read: %w", p, err))
			return nil
		}
		post, err := ParsePost(p, data)
		if err != nil {
			errs = append(errs, err)
			return nil
		}
		if post.Type != wantType {
			errs = append(errs, fmt.Errorf("%s: type %q does not match folder %q", p, post.Type, folder))
			return nil
		}
		if err := checkUnique(seenSlugs, seenParts, post); err != nil {
			errs = append(errs, err)
			return nil
		}
		if err := checkSeriesProject(seenSeriesProjects, post); err != nil {
			errs = append(errs, err)
			return nil
		}
		idx.corpus = append(idx.corpus, post)
		if post.Draft && !opts.IncludeDrafts {
			return nil
		}
		idx.insert(post)
		return nil
	})
	if walkErr != nil {
		errs = append(errs, walkErr)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	sort.Slice(idx.posts, func(i, j int) bool {
		a, b := idx.posts[i], idx.posts[j]
		if !a.Date.Equal(b.Date) {
			return a.Date.After(b.Date)
		}
		if a.Slug != b.Slug {
			return a.Slug < b.Slug
		}
		return a.Type < b.Type
	})
	for name := range idx.series {
		parts := idx.series[name]
		sort.Slice(parts, func(i, j int) bool { return parts[i].SeriesPart < parts[j].SeriesPart })
	}
	for i := range idx.posts {
		if idx.posts[i].Type == TypeNow && !idx.posts[i].Draft {
			p := idx.posts[i]
			idx.latest = &p
			break
		}
	}
	return idx, nil
}

// checkUnique records a parsed post in the corpus-wide uniqueness maps and
// reports a duplicate slug or series part, naming both files.
func checkUnique(seenSlugs map[string]string, seenParts map[string]map[int]string, p Post) error {
	key := string(p.Type) + "/" + p.Slug
	if existing, dup := seenSlugs[key]; dup {
		return fmt.Errorf("%s: field %q: duplicate %q for type %q (also used by %s)",
			p.sourcePath, "slug", p.Slug, p.Type, existing)
	}
	seenSlugs[key] = p.sourcePath

	if p.Series != "" {
		parts := seenParts[p.Series]
		if parts == nil {
			parts = make(map[int]string)
			seenParts[p.Series] = parts
		}
		if existing, dup := parts[p.SeriesPart]; dup {
			return fmt.Errorf("%s: field %q: series %q has duplicate seriesPart %d (also used by %s)",
				p.sourcePath, "seriesPart", p.Series, p.SeriesPart, existing)
		}
		parts[p.SeriesPart] = p.sourcePath
	}
	return nil
}

// seriesProject records the project reference declared by the first part of a
// series, so later parts can be checked against it.
type seriesProject struct {
	project string
	path    string
}

// checkSeriesProject enforces that every part of a series declares the same
// project reference (or none). Drafts take part: a disagreement is a content
// error whether or not the parts are published.
func checkSeriesProject(seen map[string]seriesProject, p Post) error {
	if p.Series == "" {
		return nil
	}
	first, ok := seen[p.Series]
	if !ok {
		seen[p.Series] = seriesProject{project: p.Project, path: p.sourcePath}
		return nil
	}
	if first.project == p.Project {
		return nil
	}
	return fmt.Errorf("%s: %w", p.sourcePath, fieldError("series",
		fmt.Sprintf("parts of series %q disagree on project (%q vs %q) (also declared by %s)",
			p.Series, first.project, p.Project, first.path)))
}

// insert adds a loaded post to the index.
func (idx *Index) insert(p Post) {
	key := string(p.Type) + "/" + p.Slug
	idx.byKey[key] = p
	idx.posts = append(idx.posts, p)
	if p.Series != "" {
		idx.series[p.Series] = append(idx.series[p.Series], p)
	}
}

// All returns every post in the index, newest first. When the index was built
// with LoadOptions.IncludeDrafts, drafts are included.
func (idx *Index) All() []Post { return idx.posts }

// Published returns every published post, newest first. Drafts are omitted
// even when the index was built with LoadOptions.IncludeDrafts: the feed and
// sitemap are crawler surfaces and never carry drafts.
func (idx *Index) Published() []Post {
	out := make([]Post, 0, len(idx.posts))
	for _, p := range idx.posts {
		if !p.Draft {
			out = append(out, p)
		}
	}
	return out
}

// ByType returns all posts of a type, newest first.
func (idx *Index) ByType(t Type) []Post {
	var out []Post
	for _, p := range idx.posts {
		if p.Type == t {
			out = append(out, p)
		}
	}
	return out
}

// Find returns the post with the given type and slug.
func (idx *Index) Find(t Type, slug string) (Post, bool) {
	p, ok := idx.byKey[string(t)+"/"+slug]
	return p, ok
}

// Series returns the ordered parts of a series.
func (idx *Index) Series(name string) ([]Post, bool) {
	parts, ok := idx.series[name]
	return parts, ok
}

// SeriesNames returns all series names, sorted.
func (idx *Index) SeriesNames() []string {
	names := make([]string, 0, len(idx.series))
	for name := range idx.series {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// LatestNow returns the newest published NOW post. `/now` is a published
// surface: a draft NOW never displaces it, though the draft stays reachable in
// the blog list and at its direct URL when drafts are enabled.
func (idx *Index) LatestNow() (Post, bool) {
	if idx.latest == nil {
		return Post{}, false
	}
	return *idx.latest, true
}

// Recent returns up to n newest posts.
func (idx *Index) Recent(n int) []Post {
	if n > len(idx.posts) {
		n = len(idx.posts)
	}
	return idx.posts[:n]
}

// RecentExcluding returns up to n newest posts, skipping every excluded type.
// Used by the home Recent column, which omits NOW and essays.
func (idx *Index) RecentExcluding(n int, types ...Type) []Post {
	if n <= 0 {
		return nil
	}
	excluded := make(map[Type]bool, len(types))
	for _, t := range types {
		excluded[t] = true
	}
	out := make([]Post, 0, n)
	for _, p := range idx.posts {
		if excluded[p.Type] {
			continue
		}
		out = append(out, p)
		if len(out) == n {
			break
		}
	}
	return out
}
