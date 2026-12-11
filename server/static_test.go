package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestFrontend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"index.html": "<html>app</html>", "assets/home-abc.js": "js", "hammond.png": "png"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := gin.New()
	registerFrontend(r, dir)
	r.GET("/api/known", func(c *gin.Context) { c.String(http.StatusOK, "api") })

	cases := []struct {
		method, path string
		status       int
		cache, body  string
	}{
		{"GET", "/", 200, cacheRevalidate, "app"},
		{"GET", "/vehicles/58c183f2-908a", 200, cacheRevalidate, "app"},
		{"GET", "/login/oidc?code=a.b", 200, cacheRevalidate, "app"},
		{"GET", "/assets/home-abc.js", 200, cacheForever, "js"},
		{"GET", "/hammond.png", 200, cacheRevalidate, "png"},
		{"GET", "/assets/home-old.js", 404, "no-store", "not found"},
		{"GET", "/js/app.old.js", 404, "no-store", "not found"},
		{"GET", "/api/known", 200, "", "api"},
		{"GET", "/api/ping", 404, "no-store", "not found"},
		{"POST", "/vehicles", 404, "no-store", "not found"},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status || w.Header().Get("Cache-Control") != tc.cache || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%s %s = %d, cache %q, body %q; want %d, %q, %q", tc.method, tc.path,
				w.Code, w.Header().Get("Cache-Control"), w.Body.String(), tc.status, tc.cache, tc.body)
		}
	}
}
