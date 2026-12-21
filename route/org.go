package route

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core/utils"
	"github.com/gokins/gokins/bean"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"github.com/sirupsen/logrus"
	"net/http"
)

type OrgController struct{}

func (OrgController) GetPath() string {
	return "/api/org"
}
func (c *OrgController) Routes(g gin.IRoutes) {
	g.Use(service.MidUserCheck)
	g.POST("/list", util.GinReqParseJson(c.list))
	g.POST("/new", util.GinReqParseJson(c.new))
	g.POST("/info", util.GinReqParseJson(c.info))
	g.POST("/users", util.GinReqParseJson(c.users))
	g.POST("/save", util.GinReqParseJson(c.save))
	g.POST("/rm", util.GinReqParseJson(c.rm))
	g.POST("/user/edit", util.GinReqParseJson(c.userEdit))
	g.POST("/user/rm", util.GinReqParseJson(c.userRm))
	g.POST("/pipe/add", util.GinReqParseJson(c.pipeAdd))
	g.POST("/pipe/rm", util.GinReqParseJson(c.pipeRm))
	g.POST("/vars", util.GinReqParseJson(c.vars))
	g.POST("/var/save", util.GinReqParseJson(c.varSave))
	g.POST("/var/del", util.GinReqParseJson(c.varDel))
}

func (OrgController) list(c *gin.Context, m *hbtp.Map) {
	var ls []*model.TOrgInfo
	q := m.GetString("q")
	pg, _ := m.GetInt("page")

	var err error
	var page *bean.Page
	lgusr := service.GetMidLgUser(c)
	// if comm.IsMySQL {
	gen := &bean.PageGen{
		CountCols: "org.id",
		FindCols:  "org.*",
	}
	gen.SQL = `
		select {{select}} from t_org org
		where org.deleted!=1
		`
	if !service.IsAdmin(lgusr) {
		/*gen.FindCols = "org.*,urg.perm_adm,urg.perm_rw,urg.perm_exec"
		gen.SQL = `
		select {{select}} from t_org org
		LEFT JOIN t_user_org urg on urg.uid=? and urg.org_id=org.id
		where org.deleted!=1
		and (org.public=1 or org.uid=?)
		`*/
		gen.FindCols = "org.*"
		gen.SQL = `
			select {{select}} from t_org org
			where org.deleted!=1 and
			(
			org.public=1
			or org.uid=?
			or org.id in (select urg.org_id from t_user_org urg where urg.uid=?)
			)
			`
		gen.Args = append(gen.Args, lgusr.Id)
		gen.Args = append(gen.Args, lgusr.Id)
	}
	if q != "" {
		gen.SQL += "\nAND org.name like ? "
		gen.Args = append(gen.Args, "%"+q+"%")
	}
	gen.SQL += "\nORDER BY org.aid DESC"
	page, err = comm.FindPagesCtx(c.Request.Context(), gen, &ls, pg, 10)
	//}
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	ctx := c.Request.Context()
	// Batch queries to eliminate N+1 problem in org listing
	orgIds := make([]string, len(ls))
	uids := make([]string, 0, len(ls))
	for i, v := range ls {
		orgIds[i] = v.Id
		if v.Uid != "" {
			uids = append(uids, v.Uid)
		}
	}
	pipeCounts, err := service.BatchOrgPipeCounts(ctx, orgIds)
	if err != nil {
		logrus.Warnf("org list: batch pipe counts: %v", err)
	}
	userCounts, err := service.BatchOrgUserCounts(ctx, orgIds)
	if err != nil {
		logrus.Warnf("org list: batch user counts: %v", err)
	}
	users, err := service.BatchGetUsers(ctx, uids)
	if err != nil {
		logrus.Warnf("org list: batch get users: %v", err)
	}
	for _, v := range ls {
		if usr, ok := users[v.Uid]; ok {
			v.Nick = usr.Nick
			v.Avat = usr.Avatar
		}
		v.Pipeln = pipeCounts[v.Id]
		v.Userln = userCounts[v.Id]
	}
	c.JSON(http.StatusOK, page)
}
func (OrgController) new(c *gin.Context, m *hbtp.Map) {
	name := m.GetString("name")
	desc := m.GetString("desc")
	pub := m.GetBool("public")
	if name == "" {
		c.String(http.StatusBadRequest, ErrParamMissing.Error())
		return
	}
	ctx := c.Request.Context()
	lgusr := service.GetMidLgUser(c)
	if !service.IsAdmin(lgusr) {
		uf, ok := service.GetUserInfoCtx(ctx, lgusr.Id)
		if !ok || uf.PermOrg != 1 {
			c.String(http.StatusMethodNotAllowed, ErrPermissionDenied.Error())
			return
		}
	}
	ne := &model.TOrg{
		Id:      utils.NewXid(),
		Uid:     lgusr.Id,
		Name:    name,
		Desc:    desc,
		Created: time.Now(),
		Updated: time.Now(),
	}
	if pub {
		ne.Public = 1
	}
	_, err := comm.Db.Context(ctx).InsertOne(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.JSON(http.StatusOK, &bean.IdsRes{
		Id:  ne.Id,
		Aid: ne.Aid,
	})
}

func (OrgController) info(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	if id == "" {
		c.String(http.StatusBadRequest, ErrParamMissing.Error())
		return
	}
	org := &model.TOrg{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, id, org)
	if !ok || org.Deleted == 1 {
		c.String(http.StatusNotFound, ErrNotFoundOrg.Error())
		return
	}
	perm := service.NewOrgPermCtx(ctx, service.GetMidLgUser(c), org.Id)
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, ErrPermissionDenied.Error())
		return
	}
	usr := &model.TUser{}
	ok = service.GetIdOrAidCtx(ctx, org.Uid, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user?")
		return
	}

	c.JSON(http.StatusOK, hbtp.Map{
		"org":  org,
		"user": usr,
		"perm": hbtp.Map{
			"adm":   perm.IsOrgAdmin(),
			"own":   perm.IsOrgOwner(),
			"read":  perm.CanRead(),
			"write": perm.CanWrite(),
			"exec":  perm.CanExec(),
		},
	})
}
func (OrgController) users(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	if id == "" {
		c.String(http.StatusBadRequest, ErrParamMissing.Error())
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, ErrPermissionDenied.Error())
		return
	}
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, ErrNotFoundOrg.Error())
		return
	}
	var usrs []*model.TUserOrgInfo
	// if comm.IsMySQL {
	ses := comm.Db.Context(c.Request.Context()).SQL(`
		select usr.*,urg.perm_adm,urg.perm_rw,urg.perm_exec,urg.perm_down,urg.created as join_time from t_user usr
		JOIN t_user_org urg ON urg.org_id=?
		where usr.id=urg.uid
		ORDER BY urg.created ASC
		`, perm.Org().Id)
	err := ses.Find(&usrs)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	//}
	var usrsAdm []*model.TUserOrgInfo
	var usrsOtr []*model.TUserOrgInfo
	for _, v := range usrs {
		if v.PermAdm == 1 {
			usrsAdm = append(usrsAdm, v)
		} else {
			usrsOtr = append(usrsOtr, v)
		}
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"adms": usrsAdm,
		"usrs": usrsOtr,
	})
}
func (OrgController) save(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	name := m.GetString("name")
	desc := m.GetString("desc")
	pub := m.GetBool("public")
	if name == "" {
		c.String(http.StatusBadRequest, ErrParamMissing.Error())
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, ErrNotFoundOrg.Error())
		return
	}
	if !perm.IsOrgAdmin() {
		c.String(http.StatusMethodNotAllowed, ErrPermissionDenied.Error())
		return
	}
	ne := &model.TOrg{
		Name:    name,
		Desc:    desc,
		Updated: time.Now(),
	}
	if pub {
		ne.Public = 1
	}
	_, err := comm.Db.Context(c.Request.Context()).Cols("name", "desc", "public", "updated").
		Where("id=?", perm.Org().Id).Update(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.JSON(http.StatusOK, &bean.IdsRes{
		Id:  ne.Id,
		Aid: ne.Aid,
	})
}
func (OrgController) rm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, ErrNotFoundOrg.Error())
		return
	}
	if !perm.IsOrgAdmin() {
		c.String(http.StatusMethodNotAllowed, ErrPermissionDenied.Error())
		return
	}
	ne := &model.TOrg{
		Deleted:     1,
		DeletedTime: time.Now(),
		Updated:     time.Now(),
	}
	_, err := comm.Db.Context(c.Request.Context()).Cols("deleted", "deleted_time", "updated").
		Where("id=?", perm.Org().Id).Update(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, "ok")
}
func (OrgController) userEdit(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	uid := m.GetString("uid")
	adm := m.GetBool("adm")
	rw := m.GetBool("rw")
	ex := m.GetBool("ex")
	dw := m.GetBool("dw")
	isadd := m.GetBool("add")
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	usr := &model.TUser{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, uid, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	var err error
	var isup bool
	ne := &model.TUserOrg{}
	isup, err = comm.Db.Context(ctx).Where("uid=? and org_id=?", usr.Id, perm.Org().Id).Get(ne)
	if err != nil {
		util.RespInternalErr(c, "check user org membership", err)
		return
	}
	if usr.Id == perm.LgUser().Id {
		c.String(http.StatusConflict, "can't edit yourself")
		return
	}
	if !perm.IsAdmin() {
		if adm {
			if !perm.IsOrgOwner() {
				c.String(http.StatusMethodNotAllowed, "no permission")
				return
			}
		} else {
			if !perm.IsOrgAdmin() {
				c.String(http.StatusMethodNotAllowed, "no permission")
				return
			}
		}
	}
	if adm {
		ne.PermAdm = 1
	} else {
		ne.PermAdm = 0
	}
	if !isadd {
		if rw {
			ne.PermRw = 1
		} else {
			ne.PermRw = 0
		}
		if ex {
			ne.PermExec = 1
		} else {
			ne.PermExec = 0
		}
		if dw {
			ne.PermDown = 1
		} else {
			ne.PermDown = 0
		}
	}
	if isup {
		_, err = comm.Db.Context(ctx).Cols("perm_adm", "perm_rw", "perm_exec", "perm_down").
			Where("aid=?", ne.Aid).Update(ne)
	} else {
		ne.Uid = usr.Id
		ne.OrgId = perm.Org().Id
		ne.Created = time.Now()
		_, err = comm.Db.Context(ctx).InsertOne(ne)
	}
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, fmt.Sprintf("%d", ne.Aid))
}

func (OrgController) userRm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	uid := m.GetString("uid")
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	usr := &model.TUser{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, uid, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user")
		return
	}
	ne := &model.TUserOrg{}
	ok, err := comm.Db.Context(ctx).Where("uid=? and org_id=?", usr.Id, perm.Org().Id).Get(ne)
	if err != nil {
		logrus.Warnf("org removeMember: query user org (uid=%s, org=%s): %v", usr.Id, perm.Org().Id, err)
	}
	if !ok {
		c.String(http.StatusNotFound, "not found user org")
		return
	}
	if usr.Id == perm.LgUser().Id {
		c.String(http.StatusConflict, "can't remove yourself")
		return
	}
	if !perm.IsOrgAdmin() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	_, err = comm.Db.Context(ctx).Where("aid=?", ne.Aid).Delete(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, fmt.Sprintf("%d", ne.Aid))
}

func (OrgController) pipeAdd(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	pipeId := m.GetString("pipeId")
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.IsOrgAdmin() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	ne := &model.TOrgPipe{}
	ok, err := comm.Db.Context(c.Request.Context()).Where("org_id=? and pipe_id=?", perm.Org().Id, pipeId).Get(ne)
	if err != nil {
		util.RespInternalErr(c, "query org pipe", err)
		return
	}
	if ok {
		c.String(http.StatusConflict, "pipeline exist")
		return
	}
	ne.OrgId = perm.Org().Id
	ne.PipeId = pipeId
	ne.Created = time.Now()
	_, err = comm.Db.Context(c.Request.Context()).InsertOne(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, fmt.Sprintf("%d", ne.Aid))
}

func (OrgController) pipeRm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	pipeId := m.GetString("pipeId")
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), id)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.IsOrgAdmin() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	ne := &model.TOrgPipe{}
	_, err := comm.Db.Context(c.Request.Context()).Where("org_id=? and pipe_id=?", perm.Org().Id, pipeId).Delete(ne)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, fmt.Sprintf("%d", ne.Aid))
}

func (OrgController) vars(c *gin.Context, m *hbtp.Map) {
	orgId := m.GetString("orgId")
	q := m.GetString("q")
	pg, _ := m.GetInt("page")
	if orgId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), orgId)
	if perm.Org() == nil {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	var ls []*model.TOrgVar
	var page *bean.Page
	var err error
	session := comm.Db.Context(c.Request.Context()).Where("org_id = ?", orgId)
	if q != "" {
		session.And("(name like ? or value like ?)", "%"+q+"%", "%"+q+"%")
	}
	page, err = comm.FindPageCtx(c.Request.Context(), session, &ls, pg)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	if !perm.CanWrite() {
		for _, v := range ls {
			if v.Public != 0 {
				v.Value = comm.MaskedValue
			}
		}
	}
	c.JSON(http.StatusOK, page)
}
func (OrgController) varSave(c *gin.Context, pv *bean.OrgVar) {
	if pv.Value == "" || pv.Name == "" || pv.OrgId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), pv.OrgId)
	if perm.Org() == nil {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	orgVar := &model.TOrgVar{}
	err := utils.Struct2Struct(orgVar, pv)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	if pv.Public {
		orgVar.Public = 1
	}
	tpv := &model.TOrgVar{}
	ok, err := comm.Db.Context(c.Request.Context()).Where("org_id = ? and name = ?", pv.OrgId, pv.Name).Get(tpv)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	if pv.Aid > 0 {
		if ok && tpv.Aid != pv.Aid {
			c.String(http.StatusConflict, "duplicate variable name")
			return
		}
		_, err = comm.Db.Context(c.Request.Context()).Cols("name,value,remarks,public").Where("aid = ?", pv.Aid).Update(orgVar)
		if err != nil {
			util.RespInternalErr(c, "db operation", err)
			return
		}
		c.String(http.StatusOK, "ok")
		return
	}
	if ok {
		c.String(http.StatusConflict, "duplicate variable name")
		return
	}
	_, err = comm.Db.Context(c.Request.Context()).InsertOne(orgVar)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, "ok")
}
func (OrgController) varDel(c *gin.Context, m *hbtp.Map) {
	aId, err := m.GetInt("aid")
	if err != nil || aId <= 0 {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	orgVar := &model.TOrgVar{}
	ok, err := comm.Db.Context(c.Request.Context()).Where("aid = ? ", aId).Get(orgVar)
	if err != nil {
		util.RespInternalErr(c, "query org var", err)
		return
	}
	if !ok {
		c.String(http.StatusNotFound, "not found pipe_var")
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), orgVar.OrgId)
	if perm.Org() == nil {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	_, err = comm.Db.Context(c.Request.Context()).Where("aid = ?", aId).Delete(orgVar)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, "ok")
}
