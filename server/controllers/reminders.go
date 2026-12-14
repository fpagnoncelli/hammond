package controllers

import (
	"errors"
	"net/http"
	"slices"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func RegisterReminderController(router *gin.RouterGroup) {
	router.GET("/me/reminders", getMyReminders)
	router.GET("/me/notifications", getNotificationSettings)
	router.PUT("/me/notifications", updateNotificationSettings)
	router.POST("/me/notifications/test", testNotification)
	router.POST("/me/notifications/devices", addPushDevice)
	router.DELETE("/me/notifications/devices", deletePushDevice)

	reminders := router.Group("/vehicles/:id/reminders", requireVehicleAccess)
	reminders.GET("", getVehicleReminders)
	reminders.POST("", createReminder)
	reminders.PUT("/:subId", updateReminder)
	reminders.POST("/:subId/done", completeReminder)
	reminders.DELETE("/:subId", deleteReminder)
}

func getMyReminders(c *gin.Context) {
	vehicles, err := service.GetUserVehicles(currentUserID(c))
	if err != nil {
		reminderResult(c, nil, err)
		return
	}
	active := slices.DeleteFunc(*vehicles, func(v db.Vehicle) bool { return v.IsArchived })
	reminders, err := service.GetReminders(active)
	reminderResult(c, reminders, err)
}

func getVehicleReminders(c *gin.Context) {
	vehicle, err := service.GetVehicleById(c.Param("id"))
	if err != nil {
		reminderResult(c, nil, err)
		return
	}
	reminders, err := service.GetReminders([]db.Vehicle{*vehicle})
	reminderResult(c, reminders, err)
}

func createReminder(c *gin.Context) {
	saveReminder(c, &db.Reminder{VehicleID: c.Param("id")})
}

func updateReminder(c *gin.Context) {
	if reminder, ok := findReminder(c); ok {
		saveReminder(c, reminder)
	}
}

func saveReminder(c *gin.Context, reminder *db.Reminder) {
	var request models.SaveReminderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	err := service.SaveReminder(reminder, request, currentUserID(c))
	if errors.Is(err, service.ErrAutoExpense) {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("reminder", err))
		return
	}
	reminderResult(c, reminder, err)
}

func completeReminder(c *gin.Context) {
	reminder, ok := findReminder(c)
	if !ok {
		return
	}
	var request models.CompleteReminderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	reminderResult(c, gin.H{}, service.CompleteReminder(reminder, request, currentUserID(c)))
}

func deleteReminder(c *gin.Context) {
	if reminder, ok := findReminder(c); ok {
		reminderResult(c, gin.H{}, db.DeleteReminder(reminder.ID))
	}
}

func findReminder(c *gin.Context) (*db.Reminder, bool) {
	reminder, err := db.GetReminder(c.Param("id"), c.Param("subId"))
	if err != nil {
		abortNotFound(c, "reminder")
	}
	return reminder, err == nil
}

func reminderResult(c *gin.Context, result any, err error) {
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("reminder", err))
		return
	}
	c.JSON(http.StatusOK, result)
}
