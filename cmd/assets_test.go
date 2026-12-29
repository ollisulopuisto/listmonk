package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/knadh/stuffbin"
)

// makeAssetFS returns an FS with the given files (path => contents).
func makeAssetFS(t *testing.T, files map[string]string) stuffbin.FileSystem {
	t.Helper()

	dir := t.TempDir()
	paths := []string{}
	for p, body := range files {
		src := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(src), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, src+":"+p)
	}

	fs, err := stuffbin.NewLocalFS("/", paths...)
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// Static files are cached for a year by their ?v= param, so any change in them
// has to change the version, whatever the build information says.
func TestMakeAssetVersion(t *testing.T) {
	files := func(css, icon, view string) map[string]string {
		return map[string]string{
			"/admin/static/style.css.gz": css,
			"/public/static/rss.svg":     icon,
			"/admin/views/base.html":     view,
		}
	}
	ver := func(css, icon, view string) string {
		return makeAssetVersion(makeAssetFS(t, files(css, icon, view)))
	}

	base := ver("a", "b", "c")
	if len(base) != 10 {
		t.Fatalf("unexpected version %q", base)
	}
	if v := ver("a", "b", "c"); v != base {
		t.Fatalf("version changed without a change in the files: %q, %q", base, v)
	}
	if v := ver("a", "b", "c2"); v != base {
		t.Fatalf("version changed with a file that browsers don't get: %q, %q", base, v)
	}
	if ver("a2", "b", "c") == base {
		t.Fatal("version didn't change with an admin file")
	}
	if ver("a", "b2", "c") == base {
		t.Fatal("version didn't change with a public file")
	}
}

func TestStaticServerCache(t *testing.T) {
	srv := staticServer(makeAssetFS(t, map[string]string{
		"/admin/static/style.css":             "a",
		"/admin/static/icons.svg":             "b",
		"/admin/static/js/chunks/main-1ab.js": "c",
	}))

	f := func(uri, expected string) {
		t.Helper()

		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, uri, nil))
		if out := w.Header().Get("Cache-Control"); w.Code != http.StatusOK || out != expected {
			t.Fatalf("%s: expected %q, got %d %q", uri, expected, w.Code, out)
		}
	}

	f("/admin/static/style.css?v=abc", "public, max-age=31536000, immutable")
	f("/admin/static/js/chunks/main-1ab.js", "public, max-age=31536000, immutable")
	f("/admin/static/style.css", "public, no-cache")
	f("/admin/static/icons.svg", "public, no-cache")
}
