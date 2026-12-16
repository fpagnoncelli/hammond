package controllers

import (
	"errors"
	"net/http"

	"hammond/common"
	"hammond/db"
	"hammond/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterOdoReadingController(router *gin.RouterGroup) {
	readings := router.Group("/vehicles/:id/odoReadings", requireVehicleAccess)
	readings.GET("", getOdoReadings)
	readings.POST("", createOdoReading)
	readings.DELETE("/:subId", deleteOdoReading)
}

func getOdoReadings(c *gin.Context) {
	readings, err := db.GetOdoReadings(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("odoReadings", err))
		return
	}
	c.JSON(http.StatusOK, readings)
}

func createOdoReading(c *gin.Context) {
	var request models.CreateOdoReadingRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	user := c.MustGet("userModel").(db.User)
	reading := db.OdoReading{VehicleID: c.Param("id"), UserID: user.ID, Date: request.Date,
		OdoReading: request.OdoReading, DistanceUnit: db.EntryDistanceUnit(c.Param("id"), user.DistanceUnit), Comments: request.Comments}
	if err := db.CreateOdoReading(&reading); err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("odoReadings", err))
		return
	}
	c.JSON(http.StatusCreated, reading)
}

func deleteOdoReading(c *gin.Context) {
	err := db.DeleteOdoReading(c.Param("id"), c.Param("subId"))
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		abortNotFound(c, "odoReading")
	case err != nil:
		c.JSON(http.StatusInternalServerError, common.NewError("odoReadings", err))
	default:
		c.JSON(http.StatusOK, gin.H{})
	}
}
