package controllers

import (
	"errors"
	"net/http"

	"hammond/common"
	"hammond/db"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

// ShouldBeAdmin stops the request unless the logged-in user is an admin.
func ShouldBeAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !isAdmin(c) {
			c.AbortWithStatusJSON(http.StatusForbidden, common.NewError("permission", errors.New("only an admin can do this")))
		}
	}
}

func isAdmin(c *gin.Context) bool {
	user := c.MustGet("userModel").(db.User)
	return user.ID != "" && user.Role == db.ADMIN
}

func currentUserID(c *gin.Context) string {
	return c.MustGet("userId").(string)
}

// The same answer is given for "does not exist" and "belongs to someone else",
// so ids of other users' data cannot be probed.
func abortNotFound(c *gin.Context, what string) {
	c.AbortWithStatusJSON(http.StatusNotFound, common.NewError(what, errors.New(what+" not found")))
}

// allowed turns the result of a permission check into a 404 when it fails.
func allowed(c *gin.Context, what string, ok bool, err error) bool {
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, common.NewError(what, errors.New("could not check permissions")))
		return false
	}
	if !ok {
		abortNotFound(c, what)
	}
	return ok
}

func canUseVehicle(c *gin.Context, vehicleId string) bool {
	ok, err := service.CanAccessVehicle(vehicleId, currentUserID(c))
	return allowed(c, "vehicle", ok, err)
}

// requireVehicleAccess lets through the users the vehicle in :id is shared with,
// owner included.
func requireVehicleAccess(c *gin.Context) {
	canUseVehicle(c, c.Param("id"))
}

// requireVehicleOwner lets through only the owner of the vehicle in :id.
// It runs after requireVehicleAccess, so the caller already knows the vehicle.
func requireVehicleOwner(c *gin.Context) {
	ok, err := service.IsVehicleOwner(c.Param("id"), currentUserID(c))
	if err == nil && !ok {
		c.AbortWithStatusJSON(http.StatusForbidden, common.NewError("permission", errors.New("only the vehicle owner can do this")))
		return
	}
	allowed(c, "vehicle", ok, err)
}

// requireFillupAccess checks the vehicle the fillup in :subId really belongs to,
// which is not necessarily the one in :id.
func requireFillupAccess(c *gin.Context) {
	fillup, err := service.GetFillupById(c.Param("subId"))
	if err != nil {
		abortNotFound(c, "fillup")
		return
	}
	ok, err := service.CanAccessVehicle(fillup.VehicleID, currentUserID(c))
	if allowed(c, "fillup", ok, err) {
		c.Set("entryUserId", fillup.UserID)
	}
}

// requireExpenseAccess is requireFillupAccess for expenses.
func requireExpenseAccess(c *gin.Context) {
	expense, err := service.GetExpenseById(c.Param("subId"))
	if err != nil {
		abortNotFound(c, "expense")
		return
	}
	ok, err := service.CanAccessVehicle(expense.VehicleID, currentUserID(c))
	if allowed(c, "expense", ok, err) {
		c.Set("entryUserId", expense.UserID)
	}
}

// requireOwnQuickEntry lets through only the user who created the entry in :id.
func requireOwnQuickEntry(c *gin.Context) {
	entry, err := service.GetQuickEntryById(c.Param("id"))
	if err != nil || entry.UserID != currentUserID(c) {
		abortNotFound(c, "quickEntry")
	}
}

// canSaveEntry checks the ids in the body of a fillup or expense: the vehicle
// must be one the caller uses, and the person it is assigned to must use that
// vehicle too. Someone the vehicle is no longer shared with can stay on the
// entries they already have.
func canSaveEntry(c *gin.Context, vehicleId, userId string) bool {
	if !canUseVehicle(c, vehicleId) {
		return false
	}
	if userId == c.GetString("entryUserId") {
		return true
	}
	ok, err := service.CanAccessVehicle(vehicleId, userId)
	return allowed(c, "user", ok, err)
}
