package service

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/model"
)

const LgUserKey = "lguser"

func MidUserCheck(c *gin.Context) {
	usr, ok := CurrUserCache(c)
	if !ok || usr == nil {
		c.String(http.StatusForbidden, "Not Auth")
		c.Abort()
		return
	}
	if !IsAdmin(usr) && usr.Active != 1 {
		c.String(http.StatusForbidden, "Not Auth")
		c.Abort()
		return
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
