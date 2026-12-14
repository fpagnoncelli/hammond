package controllers

import (
	"errors"
	"log"
	"net/http"

	"hammond/common"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func getNotificationSettings(c *gin.Context) {
	settings, err := service.GetNotificationSettings(currentUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("notifications", err))
		return
	}
	c.JSON(http.StatusOK, settings)
}

func updateNotificationSettings(c *gin.Context) {
	var request models.NotificationSettings
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	if err := service.UpdateNotificationSettings(currentUserID(c), request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("notifications", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func testNotification(c *gin.Context) {
	if err := service.SendTestNotification(currentUserID(c)); err != nil {
		log.Printf("test notification: %v", err)
		c.JSON(http.StatusUnprocessableEntity, common.NewError("notifications", errors.New("the notification was not sent")))
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
