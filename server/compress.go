package main

import (
	"path"
	"strings"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// compress sends text gzipped: data, scripts, styles and pages.
func compress() gin.HandlerFunc {
	return gzip.Gzip(gzip.DefaultCompression, gzip.WithMinLength(1024), gzip.WithCustomShouldCompressFn(isCompressible))
}

func isCompressible(c *gin.Context) bool {
	p := c.Request.URL.Path
	if c.GetHeader("Range") != "" || !strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
		return false
	}
	if isAPIPath(p) {
		// Downloads keep their size, and are mostly compressed already. The
		// calendar has a Content-Length, and gzip marks as compressed, without
		// compressing it, a short response that has one.
		return !strings.HasPrefix(p, "/api/calendar/") && !strings.HasPrefix(p, "/api/attachments/") && !strings.HasPrefix(p, "/api/backups/")
	}
	switch path.Ext(p) {
	case "", ".html", ".js", ".css", ".json", ".svg":
		return true
	}
	return false
}
