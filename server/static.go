package main

import (
	"net/http"
	"path"
	"strings"

	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

const (
	// Vite puts a content hash in these names: a changed file gets a new URL.
	cacheForever = "public, max-age=31536000, immutable"
	// Always ask the server first, so an upgrade is picked up right away.
	cacheRevalidate = "no-cache"
)

// registerFrontend serves the built UI from dir.
//
// Client-side routes (/vehicles/123) get index.html. Missing files and
// unknown API paths get a 404: answering those with index.html makes browsers
// cache HTML under a .js URL and makes wrong API calls look successful.
func registerFrontend(r *gin.Engine, dir string) {
	files := static.LocalFile(dir, true)
	index := path.Join(dir, "index.html")

	r.Use(func(c *gin.Context) {
		p := c.Request.URL.Path
		if !isAPIPath(p) && files.Exists("/", p) {
			if strings.HasPrefix(p, "/assets/") {
				c.Header("Cache-Control", cacheForever)
			} else {
				c.Header("Cache-Control", cacheRevalidate)
			}
		}
	})
	r.Use(static.Serve("/", files))

	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		isRead := c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead
		if !isRead || isAPIPath(p) || path.Ext(p) != "" {
			c.Header("Cache-Control", "no-store")
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.Header("Cache-Control", cacheRevalidate)
		c.File(index)
	})
}

func isAPIPath(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/")
}
