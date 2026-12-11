package main

import (
	"context"
	"net/http"
	"time"

	"hammond/db"

	"github.com/gin-gonic/gin"
)

const (
	healthLivePath  = "/api/health/live"
	healthReadyPath = "/api/health/ready"
)

// registerHealth adds probe endpoints for Docker and Kubernetes.
//
// live:  the process is up and serving HTTP; never touches the database.
// ready: the database answers; used to decide whether to send traffic.
func registerHealth(r *gin.Engine) {
	r.GET(healthLivePath, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET(healthReadyPath, func(c *gin.Context) {
		if err := pingDB(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func pingDB(ctx context.Context) error {
	if db.DB == nil {
		return errDBNotInitialized
	}
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return sqlDB.PingContext(ctx)
}

type healthError string

func (e healthError) Error() string { return string(e) }

const errDBNotInitialized = healthError("database not initialized")
