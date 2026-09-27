package content

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// folderTypes maps blog subdirectories to the post type they contain.
var folderTypes = map[string]Type{
	"deepdives": TypeDeepDive,
	"projects":  TypeProject,
	"now":       TypeNow,
}

// Index is the in-memory store of all parsed posts.
type Index struct {
	posts  []Post            // sorted by date, newest first
	byKey  map[string]Post   // "type/slug" -> post
	series map[string][]Post // series name -> parts ordered by seriesPart
	latest *Post             // newest NOW post
}

// Load walks dir, parses every markdown post and builds the in-memory index.
// It fails loudly on any invalid content.
func Load(dir string) (*Index, error) {
	idx := &Index{
		byKey:  make(map[string]Post),
		series: make(map[string][]Post),
	}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir {
				if _, ok := folderTypes[d.Name()]; !ok {
					return fmt.Errorf("unknown content directory %q", d.Name())
				}
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		folder := filepath.Base(filepath.Dir(path))
		wantType, ok := folderTypes[folder]
		if !ok {
			return fmt.Errorf("post %s is not inside a known content directory", path)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p, err := ParsePost(d.Name(), data)
		if err != nil {
			return err
		}
		if p.Type != wantType {
			return fmt.Errorf("%s: type %q does not match folder %q", path, p.Type, folder)
		}
		if p.Draft {
			return nil
		}
		return idx.add(p)
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(idx.posts, func(i, j int) bool { return idx.posts[i].Date.After(idx.posts[j].Date) })
	for name := range idx.series {
		parts := idx.series[name]
		sort.Slice(parts, func(i, j int) bool { return parts[i].SeriesPart < parts[j].SeriesPart })
	}
	for i := range idx.posts {
		if idx.posts[i].Type == TypeNow {
			p := idx.posts[i]
			idx.latest = &p
			break
		}
	}
	return idx, nil
}

func (idx *Index) add(p Post) error {
	key := string(p.Type) + "/" + p.Slug
	if _, dup := idx.byKey[key]; dup {
		return fmt.Errorf("duplicate slug %q for type %q", p.Slug, p.Type)
	}
	if p.Series != "" {
		for _, part := range idx.series[p.Series] {
			if part.SeriesPart == p.SeriesPart {
				return fmt.Errorf("series %q has duplicate seriesPart %d", p.Series, p.SeriesPart)
			}
		}
	}
	idx.byKey[key] = p
	idx.posts = append(idx.posts, p)
	if p.Series != "" {
		idx.series[p.Series] = append(idx.series[p.Series], p)
	}
	return nil
}

// All returns every post, newest first.
func (idx *Index) All() []Post { return idx.posts }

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

// LatestNow returns the newest NOW post.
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

// RecentNonNow returns up to n newest posts excluding NOW posts.
// NOW posts have their own home column, so they stay out of Recent.
func (idx *Index) RecentNonNow(n int) []Post {
	var out []Post
	for _, p := range idx.posts {
		if p.Type == TypeNow {
			continue
		}
		out = append(out, p)
		if len(out) == n {
			break
		}
	}
	return out
}
