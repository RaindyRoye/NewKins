package service

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/model"
)

const LgUserKey = "lguser"

// MidUserCheck is the gin middleware that validates the authenticated user.
// It retrieves the current user from the cache/database using the request's
// context, then verifies that the user is either an admin or has been activated.
// If the user is invalid or not authorized, the request is aborted with 403.
func MidUserCheck(c *gin.Context) {
	MidUserCheckCtx(c.Request.Context(), c)
}

// MidUserCheckCtx is the context-aware version of MidUserCheck. It uses the
// provided context for database queries and cache lookups, enabling request-scoped
// cancellation and timeout.
func MidUserCheckCtx(ctx context.Context, c *gin.Context) {
	usr, ok := CurrUserCacheCtx(ctx, c)
	if !ok || (!IsAdmin(usr) && usr.Active != 1) {
		c.String(http.StatusForbidden, "Not Auth")
		c.Abort()
	}
	c.Set(LgUserKey, usr)
	c.Next()
}
func GetMidLgUser(c *gin.Context) *model.TUser {
	usr, ok := c.Get(LgUserKey)
	if !ok {
		return nil
	}
	lguser, ok := usr.(*model.TUser)
	if !ok {
		return nil
	}
	return lguser
}
