package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevServerBlocksDirectoryListingAndSensitiveFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sub := filepath.Join(dir, "assets")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for rel, content := range map[string]string{
		"assets/hello.txt": "hello",
		"ggui.toml":        "secret = true\n",
		"go.mod":           "module example.com/app\n",
		"go.sum":           "hash\n",
		"signing.p12":      "pkcs12",
		"private.pem":      "pem",
		"api.key":          "key",
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	done := make(chan struct{})
	close(done)
	s := &Server{
		pkgDir: dir,
		index:  []byte("<html>index</html>"),
		cur:    &build{id: "1", done: done},
	}

	// Directory request without Accept: text/html must return 404 (never directory listing).
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/assets/", nil)
	s.serveAsset(rec, req, "assets")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /assets/ status = %d, want 404 (body=%q)", rec.Code, rec.Body.String())
	}

	// Directory request with Accept: text/html gets SPA index (never directory listing).
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/assets/", nil)
	req.Header.Set("Accept", "text/html")
	s.serveAsset(rec, req, "assets")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<html>index</html>") {
		t.Fatalf("GET /assets/ (HTML) = (%d, %q), want SPA index", rec.Code, rec.Body.String())
	}

	// Sensitive config, module, and key files must be blocked with 404.
	for _, blocked := range []string{"ggui.toml", "go.mod", "go.sum", "signing.p12", "private.pem", "api.key"} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/"+blocked, nil)
		s.serveAsset(rec, req, blocked)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /%s status = %d, want 404", blocked, rec.Code)
		}
	}

	// Regular static asset still works.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/assets/hello.txt", nil)
	s.serveAsset(rec, req, "assets/hello.txt")
	if rec.Code != http.StatusOK || rec.Body.String() != "hello" {
		t.Fatalf("GET /assets/hello.txt = (%d, %q), want (200, hello)", rec.Code, rec.Body.String())
	}
}
