package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<script>\r\na()\r\n</script><script src=\"x.js\"></script>"), 0o600)
	r := gin.New()
	r.Use(securityHeaders(dir))
	registerFrontend(r, dir)
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	// The hash of "\na()\n", as the browser computes it.
	want := "script-src 'self' 'sha256-x+0K41gpPfNZvjHhZ26OxEXtxRMEPkgtUEMZoFwk0HA='; object-src"
	for _, path := range []string{"/", "/vehicles/1"} {
		if got := get(path).Header().Get("Content-Security-Policy"); !strings.HasPrefix(got, want) {
			t.Errorf("%s: policy %q, want %q", path, got, want)
		}
	}
	if got := get("/api/none").Header().Get("Referrer-Policy"); got != "same-origin" {
		t.Errorf("referrer policy %q", got)
	}
}
