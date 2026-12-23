package main

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

var inlineScript = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// securityHeaders lets the pages run only our own scripts, and other sites
// neither frame them nor see their addresses, which can contain tokens.
func securityHeaders(dir string) gin.HandlerFunc {
	policy := "script-src 'self'" + scriptHashes(path.Join(dir, "index.html")) +
		"; object-src 'none'; base-uri 'self'; frame-ancestors 'self'"
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Referrer-Policy", "same-origin")
		if !isAPIPath(c.Request.URL.Path) {
			c.Header("Content-Security-Policy", policy)
		}
	}
}

// scriptHashes allows the scripts written in the page itself.
func scriptHashes(page string) string {
	html, _ := os.ReadFile(page)
	hashes := ""
	// Browsers read every line break as \n.
	for _, script := range inlineScript.FindAllStringSubmatch(strings.ReplaceAll(string(html), "\r\n", "\n"), -1) {
		sum := sha256.Sum256([]byte(script[1]))
		hashes += " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	}
	return hashes
}
