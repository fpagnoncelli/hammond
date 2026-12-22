package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCompress(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(compress())
	long := strings.Repeat("hammond ", 1000)
	r.NoRoute(func(c *gin.Context) {
		if strings.Contains(c.Request.URL.Path, "short") {
			c.String(http.StatusOK, "short")
			return
		}
		c.String(http.StatusOK, long)
	})
	cases := []struct {
		path, header, value string
		gzipped             bool
	}{
		{"/api/me/vehicles", "", "", true},
		{"/assets/home-abc.js", "", "", true},
		{"/vehicles/58c183f2", "", "", true},
		{"/api/short", "", "", false},
		{"/hammond.png", "", "", false},
		{"/api/attachments/58c183f2/file", "", "", false},
		{"/api/backups/hammond.tar.gz", "", "", false},
		{"/assets/home-abc.js", "Range", "bytes=0-10", false},
		{"/assets/home-abc.js", "Accept-Encoding", "identity", false},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("Accept-Encoding", "gzip")
		if tc.header != "" {
			req.Header.Set(tc.header, tc.value)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if got := w.Header().Get("Content-Encoding") == "gzip"; got != tc.gzipped {
			t.Errorf("%s %s: gzipped %v, want %v", tc.path, tc.value, got, tc.gzipped)
			continue
		}
		if !tc.gzipped {
			continue
		}
		reader, err := gzip.NewReader(w.Body)
		if err != nil {
			t.Fatal(err)
		}
		if body, err := io.ReadAll(reader); err != nil || string(body) != long {
			t.Errorf("%s: wrong body, %v", tc.path, err)
		}
	}
}
