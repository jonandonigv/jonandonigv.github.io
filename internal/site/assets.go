package site

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Content-hashed asset URLs: CSS and JS files get a ?v=<hash> query so their
// URL changes whenever their bytes change. The version rides in the query
// string because there is no build step and no hashed filenames.
const (
	// assetVersionLength is how many SHA-256 hex characters a version keeps.
	assetVersionLength = 8
	// immutableCacheControl is safe only for a versioned URL whose version
	// matches the file currently served.
	immutableCacheControl = "public, max-age=31536000, immutable"
	// shortCacheControl covers everything else, so a stale version self-heals
	// while unversioned assets (images) stay cheap to refresh.
	shortCacheControl = "public, max-age=300"
)

// HashAssets versions every CSS and JS file in the static filesystem. Keys are
// paths relative to the static root ("css/custom.css"), values are the first
// eight hex characters of the file's SHA-256 digest. Images, the favicon and
// any other asset are deliberately left unversioned.
func HashAssets(fsys fs.FS) (map[string]string, error) {
	versions := make(map[string]string)
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasPrefix(name, "css/") && !strings.HasPrefix(name, "js/") {
			return nil
		}
		switch path.Ext(name) {
		case ".css", ".js":
		default:
			return nil
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		sum := sha256.Sum256(data)
		versions[name] = hex.EncodeToString(sum[:])[:assetVersionLength]
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("hash static assets: %w", err)
	}
	return versions, nil
}

// assetURL returns the public URL for an asset path relative to the static
// root. Only hashed CSS/JS get a version; anything else renders unversioned.
func assetURL(name string, versions map[string]string) string {
	if v, ok := versions[name]; ok && v != "" {
		return "/static/" + name + "?v=" + v
	}
	return "/static/" + name
}

// staticHandler serves the static filesystem under /static/. A request whose
// ?v= matches the startup hash may be cached forever; a stale or missing
// version gets a short lifetime. Unknown files keep the FileServer's 404 and
// carry no cache header, so a file added later is not masked by a cached miss.
func staticHandler(fsys fs.FS, versions map[string]string) http.Handler {
	files := http.StripPrefix("/static/", http.FileServerFS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/static/")
		cacheControl := shortCacheControl
		if v, ok := versions[name]; ok && v != "" && r.URL.Query().Get("v") == v {
			cacheControl = immutableCacheControl
		}
		files.ServeHTTP(&cacheWriter{ResponseWriter: w, cacheControl: cacheControl}, r)
	})
}

// cacheWriter applies Cache-Control only to successful responses. A 404 must
// stay uncached even when the request carried a current-looking version.
type cacheWriter struct {
	http.ResponseWriter
	cacheControl string
	wroteHeader  bool
}

func (w *cacheWriter) WriteHeader(code int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	if code >= http.StatusOK && code < http.StatusMultipleChoices {
		w.Header().Set("Cache-Control", w.cacheControl)
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *cacheWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
