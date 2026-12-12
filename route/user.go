package route

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core/utils"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/pkg/middleware"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"xorm.io/xorm"
)

// UserController handles user-related API endpoints.
// Dependencies are injected via constructor to improve testability and reduce global state.
type UserController struct {
	db *xorm.Engine
}

// NewUserController creates a UserController with injected dependencies.
// If db is nil, it falls back to comm.Db for backward compatibility.
func NewUserController(db *xorm.Engine) *UserController {
	if db == nil {
		db = comm.Db
	}
	return &UserController{db: db}
}

// passRateLimiter limits password change attempts to 5 per minute per IP
// to mitigate brute-force attacks on the password change endpoint.
var passRateLimiter = middleware.NewRateLimiter(5, time.Minute)

func (UserController) GetPath() string {
	return "/api/user"
}
func (uc *UserController) Routes(g gin.IRoutes) {
	g.Use(service.MidUserCheck)
	g.POST("/page", util.GinReqParseJson(uc.page))
	g.POST("/new", util.GinReqParseJson(uc.new))
	g.POST("/info", util.GinReqParseJson(uc.info))
	g.POST("/upinfo", util.GinReqParseJson(uc.upinfo))
	g.POST("/upass", middleware.MidRateLimit(passRateLimiter), util.GinReqParseJson(uc.upass))
	g.POST("/active", util.GinReqParseJson(uc.active))
	g.POST("/perm", util.GinReqParseJson(uc.perm))
}
func (uc *UserController) page(c *gin.Context, m *hbtp.Map) {
	var ls []*model.TUser
	q := m.GetString("q")
	pg, _ := m.GetInt("page")

	ctx := c.Request.Context()
	ses := uc.db.Context(ctx).OrderBy("aid ASC")
	if q != "" {
		ses.And("name like ? or nick like ?", "%"+q+"%", "%"+q+"%")
	}

	page, err := comm.FindPageCtx(ctx, ses, &ls, pg, 20)
	if err != nil {
		util.RespInternalErr(c, "user page query", err)
		return
	}
	c.JSON(http.StatusOK, page)
}
func (uc *UserController) new(c *gin.Context, m *hbtp.Map) {
	name := strings.TrimSpace(m.GetString("name"))
	nick := strings.TrimSpace(m.GetString("nick"))
	pass := m.GetString("pass")
	// pmUser:=m.GetBool("pmUser")
	// pmOrg:=m.GetBool("pmOrg")
	// pmPipe:=m.GetBool("pmPipe")
	if name == "" || nick == "" || pass == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	lgusr := service.GetMidLgUser(c)
	if !service.IsAdmin(lgusr) {
		uf, ok := service.GetUserInfoCtx(ctx, lgusr.Id)
		if !ok || uf.PermUser != 1 {
			c.String(http.StatusMethodNotAllowed, "no permission")
			return
		}
	}
	_, ok := service.FindUserNameCtx(ctx, name)
	if ok {
		c.String(http.StatusConflict, "reged")
		return
	}
	ne := &model.TUser{
		Id:        utils.NewXid(),
		Name:      name,
		Pass:      utils.Md5String(pass),
		Nick:      nick,
		Created:   time.Now(),
		LoginTime: time.Now(),
		Active:    1,
	}
	/*if pmUser{
		ne.NewUser=1
	}
	if pmOrg{
		ne.NewOrg=1
	}
	if pmPipe{
		ne.NewPipe=1
	}*/
	_, err := uc.db.Context(ctx).InsertOne(ne)
	if err != nil {
		util.RespInternalErr(c, "create user", err)
		return
	}
	c.String(http.StatusOK, ne.Id)
}

func (uc *UserController) info(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	if id == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	usr := &model.TUser{}
	ok := service.GetIdOrAidCtx(ctx, id, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	uinfo, _ := service.GetUserInfoCtx(ctx, usr.Id)
	c.JSON(http.StatusOK, hbtp.Map{
		"user": usr,
		"info": uinfo,
	})
}
func (uc *UserController) upinfo(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	nick := strings.TrimSpace(m.GetString("nick"))
	phone := m.GetString("phone")
	email := m.GetString("email")
	remark := m.GetString("remark")
	if id == "" || nick == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	usr := &model.TUser{}
	ok := service.GetIdOrAidCtx(ctx, id, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	lgusr := service.GetMidLgUser(c)
	if !service.IsAdmin(lgusr) && usr.Id != lgusr.Id {
		c.String(http.StatusMethodNotAllowed, "is not you")
		return
	}
	uinfo, isup := service.GetUserInfoCtx(ctx, usr.Id)
	usr.Nick = nick

	// Use transaction to ensure atomicity of multi-table updates
	session := uc.db.NewSession()
	defer func() { _ = session.Close() }()
	if err := session.Begin(); err != nil {
		util.RespInternalErr(c, "begin transaction", err)
		return
	}

	if _, err := session.Cols("nick").Where("id=?", usr.Id).Update(usr); err != nil {
		_ = session.Rollback()
		util.RespInternalErr(c, "update user nick", err)
		return
	}
	uinfo.Phone = phone
	uinfo.Email = email
	uinfo.Remark = remark
	if isup {
		if _, err := session.Cols("phone", "email", "remark").
			Where("id=?", usr.Id).Update(uinfo); err != nil {
			_ = session.Rollback()
			util.RespInternalErr(c, "update user info", err)
			return
		}
	} else {
		uinfo.Id = usr.Id
		if _, err := session.InsertOne(uinfo); err != nil {
			_ = session.Rollback()
			util.RespInternalErr(c, "insert user info", err)
			return
		}
	}

	if err := session.Commit(); err != nil {
		util.RespInternalErr(c, "commit transaction", err)
		return
	}

	service.ClearUserCache(usr.Id)
	c.String(http.StatusOK, usr.Id)
}
func (uc *UserController) upass(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	olds := m.GetString("olds")
	pass := m.GetString("pass")
	if id == "" || pass == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	lgusr := service.GetMidLgUser(c)
	usr := &model.TUser{}
	if id == lgusr.Id {
		usr = lgusr
	} else {
		ok := service.GetIdOrAidCtx(ctx, id, usr)
		if !ok {
			c.String(http.StatusNotFound, "not found user")
			return
		}
	}

	if comm.NotUpPass && !service.IsAdmin(lgusr) {
		c.String(http.StatusForbidden, "can't update")
		return
	}
	if usr.Id == lgusr.Id {
		if olds == "" {
			c.String(http.StatusBadRequest, "param err1")
			return
		}
		if usr.Pass != utils.Md5String(olds) {
			c.String(http.StatusUnauthorized, "old pass err")
			return
		}
	} else if !service.IsAdmin(lgusr) {
		c.String(http.StatusMethodNotAllowed, "is not admin")
		return
	}

	usr.Pass = utils.Md5String(pass)
	_, err := uc.db.Context(ctx).Cols("pass").Where("id=?", usr.Id).Update(usr)
	if err != nil {
		util.RespInternalErr(c, "update user password", err)
		return
	}
	service.ClearUserCache(usr.Id)
	c.String(http.StatusOK, usr.Id)
}
func (uc *UserController) active(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	act := m.GetString("act")
	if id == "" || act == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	lgusr := service.GetMidLgUser(c)
	if !service.IsAdmin(lgusr) {
		c.String(http.StatusMethodNotAllowed, "is not admin")
		return
	}
	usr := &model.TUser{}
	ok := service.GetIdOrAidCtx(ctx, id, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	if act == "1" {
		usr.Active = 1
	} else {
		usr.Active = 0
	}
	_, err := uc.db.Context(ctx).Cols("active").Where("id=?", usr.Id).Update(usr)
	if err != nil {
		util.RespInternalErr(c, "update user active status", err)
		return
	}
	service.ClearUserCache(usr.Id)
	c.String(http.StatusOK, usr.Id)
}
func (uc *UserController) perm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	permUser := m.GetBool("permUser")
	permOrg := m.GetBool("permOrg")
	permPipe := m.GetBool("permPipe")
	if id == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	lgusr := service.GetMidLgUser(c)
	if !service.IsAdmin(lgusr) {
		uf, ok := service.GetUserInfoCtx(ctx, lgusr.Id)
		if !ok || uf.PermUser != 1 {
			c.String(http.StatusMethodNotAllowed, "no permission")
			return
		}
	}
	usr := &model.TUser{}
	ok := service.GetIdOrAidCtx(ctx, id, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	uinfo, isup := service.GetUserInfoCtx(ctx, usr.Id)
	if permUser {
		uinfo.PermUser = 1
	} else {
		uinfo.PermUser = 0
	}
	if permOrg {
		uinfo.PermOrg = 1
	} else {
		uinfo.PermOrg = 0
	}
	if permPipe {
		uinfo.PermPipe = 1
	} else {
		uinfo.PermPipe = 0
	}
	var err error
	if isup {
		_, err = uc.db.Context(ctx).Cols("perm_user", "perm_org", "perm_pipe").
			Where("id=?", usr.Id).Update(uinfo)
	} else {
		uinfo.Id = usr.Id
		_, err = uc.db.Context(ctx).InsertOne(uinfo)
	}
	if err != nil {
		util.RespInternalErr(c, "update user permissions", err)
		return
	}
	service.ClearUserCache(usr.Id)
	c.String(http.StatusOK, usr.Id)
}
