package controllers

import (
	"errors"
	"net/http"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterUserController(router *gin.RouterGroup) {
	router.GET("/users", allUsers)
	router.PUT("/users/:id", ShouldBeAdmin(), updateUser)
	router.DELETE("/users/:id", ShouldBeAdmin(), deleteUser)
	router.POST("/users/:id/unlink", ShouldBeAdmin(), unlinkUser)
	router.POST("/users/:id/enable", ShouldBeAdmin(), enableUser)
	router.POST("/users/:id/disable", ShouldBeAdmin(), disableUser)
	router.POST("/users/:id/totp/reset", ShouldBeAdmin(), resetUserTotp)
}

func allUsers(c *gin.Context) {
	users, err := service.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}
	if !isAdmin(c) {
		// Everybody needs the names to share a vehicle, nothing else.
		names := make([]models.UserNameModel, 0, len(*users))
		for _, user := range *users {
			names = append(names, models.UserNameModel{ID: user.ID, Name: user.Name})
		}
		c.JSON(http.StatusOK, names)
		return
	}
	c.JSON(http.StatusOK, users)

}
func updateUser(c *gin.Context) {
	var request models.UpdateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	if c.Param("id") == currentUserID(c) && *request.Role != db.ADMIN {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("user", errors.New("you cannot remove your own admin role")))
		return
	}
	userError(c, service.UpdateUser(c.Param("id"), request))
}

func deleteUser(c *gin.Context) {
	if c.Param("id") == currentUserID(c) {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("user", errors.New("you cannot delete yourself")))
		return
	}
	userError(c, service.DeleteUser(c.Param("id")))
}

func unlinkUser(c *gin.Context) {
	userError(c, service.UnlinkOIDCUser(c.Param("id")))
}

func userError(c *gin.Context, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, gin.H{})
	case errors.Is(err, gorm.ErrRecordNotFound):
		abortNotFound(c, "user")
	default:
		c.JSON(http.StatusUnprocessableEntity, common.NewError("user", err))
	}
}

func enableUser(c *gin.Context) {
	var searchByIdQuery models.SearchByIdQuery
	if err := c.ShouldBindUri(&searchByIdQuery); err == nil {
		userError(c, service.SetDisabledStatusForUser(searchByIdQuery.Id, false))
	} else {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
	}

}
func disableUser(c *gin.Context) {
	var searchByIdQuery models.SearchByIdQuery
	if err := c.ShouldBindUri(&searchByIdQuery); err == nil {
		userError(c, service.SetDisabledStatusForUser(searchByIdQuery.Id, true))
	} else {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
	}

}

// resetUserTotp turns off two-step login for a user who lost the phone.
func resetUserTotp(c *gin.Context) {
	if _, err := service.GetUserById(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, common.NewError("totp", err))
		return
	}
	if err := service.DisableTotp(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("totp", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
