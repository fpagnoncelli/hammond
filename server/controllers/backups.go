package controllers

import (
	"errors"
	"log"
	"net/http"

	"hammond/common"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func RegisterBackupController(router *gin.RouterGroup) {
	backups := router.Group("/backups", ShouldBeAdmin())
	backups.GET("", getBackups)
	backups.POST("", createBackup)
	backups.POST("/upload", uploadBackup)
	backups.GET("/:name/file", downloadBackup)
	backups.POST("/:name/restore", restoreBackup)
	backups.DELETE("/:name", deleteBackup)
}

func backupError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBackupNotFound):
		c.JSON(http.StatusNotFound, common.NewError("backup", err))
	case errors.Is(err, service.ErrInvalidBackup):
		c.JSON(http.StatusUnprocessableEntity, common.NewError("backup", err))
	default:
		log.Printf("backups: %v", err)
		c.JSON(http.StatusInternalServerError, common.NewError("backup", err))
	}
}

func getBackups(c *gin.Context) {
	backups, err := service.ListBackups()
	if err != nil {
		backupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"backups": backups, "config": service.GetBackupConfig()})
}

func createBackup(c *gin.Context) {
	backup, err := service.CreateBackup()
	if err != nil {
		backupError(c, err)
		return
	}
	c.JSON(http.StatusCreated, backup)
}

func uploadBackup(c *gin.Context) {
	formFile, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("backup", err))
		return
	}
	file, err := formFile.Open()
	if err != nil {
		backupError(c, err)
		return
	}
	defer file.Close()
	backup, err := service.SaveUploadedBackup(file)
	if err != nil {
		backupError(c, err)
		return
	}
	c.JSON(http.StatusCreated, backup)
}

func downloadBackup(c *gin.Context) {
	file, err := service.GetBackupPath(c.Param("name"))
	if err != nil {
		backupError(c, err)
		return
	}
	c.FileAttachment(file, c.Param("name"))
}

func restoreBackup(c *gin.Context) {
	previous, err := service.RestoreBackup(c.Param("name"))
	if err != nil {
		backupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"previous": previous})
}

func deleteBackup(c *gin.Context) {
	if err := service.DeleteBackup(c.Param("name")); err != nil {
		backupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
