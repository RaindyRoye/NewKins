package route

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gokins/core/common"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core/utils"
	"github.com/gokins/gokins/bean"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"github.com/sirupsen/logrus"
)

type ArtifactController struct{}

func (ArtifactController) GetPath() string {
	return "/api/art"
}
func (c *ArtifactController) Routes(g gin.IRoutes) {
	g.Use(service.MidUserCheck)
	g.POST("/org-list", util.GinReqParseJson(c.orgList))
	g.POST("/info", util.GinReqParseJson(c.info))
	g.POST("/edit", util.GinReqParseJson(c.edit))
	g.POST("/rm", util.GinReqParseJson(c.rm))
	g.POST("/package/list", util.GinReqParseJson(c.packageList))
	g.POST("/version/list", util.GinReqParseJson(c.versionList))
	g.POST("/version/infos", util.GinReqParseJson(c.versionInfos))
	g.POST("/version/url", util.GinReqParseJson(c.versionUrl))
	g.POST("/version/save", util.GinReqParseJson(c.versionSave))
	g.POST("/version/rm", util.GinReqParseJson(c.versionRm))
}
func (ArtifactController) orgList(c *gin.Context, m *hbtp.Map) {
	orgId := m.GetString("orgId")
	q := m.GetString("q")
	pg, _ := m.GetInt("page")
	if orgId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, orgId)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, "No Auth")
		return
	}
	ls := make([]*model.TArtifactory, 0)
	var err error
	var page *bean.Page
	// if comm.IsMySQL {
	gen := &bean.PageGen{
		CountCols: "art.aid",
		FindCols:  "art.*",
	}
	gen.SQL = `
			select {{select}} from t_artifactory art 
			where art.deleted != 1 and art.org_id=?
		    `
	gen.Args = append(gen.Args, perm.Org().Id)
	if q != "" {
		gen.SQL += "\nAND art.name like ? "
		gen.Args = append(gen.Args, "%"+q+"%")
	}
	gen.SQL += "\nORDER BY art.aid DESC"
	page, err = comm.FindPagesCtx(c.Request.Context(), gen, &ls, pg, 20)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	//}
	ctx := c.Request.Context()
	// Batch load users for all repos to avoid N+1 queries
	uidSet := make(map[string]bool)
	for _, v := range ls {
		if v.Uid != "" {
			uidSet[v.Uid] = true
		}
	}
	uids := make([]string, 0, len(uidSet))
	for uid := range uidSet {
		uids = append(uids, uid)
	}
	userMap, err := service.BatchGetUsers(ctx, uids)
	if err != nil {
		util.RespInternalErr(c, "batch get users", err)
		return
	}

	// Batch count packages for all repos to avoid N+1 queries
	repoIds := make([]string, len(ls))
	for i, v := range ls {
		repoIds[i] = v.Id
	}
	pkgCountMap, err := service.BatchCountArtifactPackages(ctx, repoIds)
	if err != nil {
		util.RespInternalErr(c, "batch count packages", err)
		return
	}

	// Enrich repos with batch data
	for _, v := range ls {
		if usr, ok := userMap[v.Uid]; ok {
			v.Nick = usr.Nick
			v.Avat = usr.Avatar
		}
		v.Artln = pkgCountMap[v.Id]
	}
	c.JSON(http.StatusOK, page)
}
func (ArtifactController) info(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	arty := &model.TArtifactory{}
	ok := service.GetIdOrAidCtx(c.Request.Context(), id, arty)
	if !ok || arty.Deleted == 1 {
		c.String(http.StatusNotFound, "not found art")
		return
	}
	perm := service.NewOrgPermCtx(c.Request.Context(), service.GetMidLgUser(c), arty.OrgId)
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	usr := &model.TUser{}
	ok = service.GetIdOrAidCtx(c.Request.Context(), arty.Uid, usr)
	if !ok {
		c.String(http.StatusNotFound, "not found user?")
		return
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"arty": arty,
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
func (ArtifactController) edit(c *gin.Context, m *hbtp.Map) {
	orgId := m.GetString("orgId")
	id := m.GetString("id")
	name := strings.TrimSpace(m.GetString("name"))
	desc := strings.TrimSpace(m.GetString("desc"))
	disabled := m.GetBool("disabled")
	if name == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, orgId)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	ctx := c.Request.Context()
	var err error
	ne := &model.TArtifactory{}
	isup := service.GetIdOrAidCtx(ctx, id, ne)
	ne.Name = name
	ne.Desc = desc
	if disabled {
		ne.Disabled = 1
	} else {
		ne.Disabled = 0
	}
	ne.Updated = time.Now()
	if isup {
		if ne.OrgId != perm.Org().Id {
			c.String(http.StatusMethodNotAllowed, "No Permission")
			return
		}
		_, err = comm.Db.Context(ctx).Cols("name", "desc", "disabled", "updated").Where("id=?", ne.Id).Update(ne)
	} else {
		ne.Id = utils.NewXid()
		ne.Uid = lgusr.Id
		ne.OrgId = perm.Org().Id
		ne.Created = time.Now()

		ln := 0
		ne.Identifier = strings.ToLower(utils.RandomString(8))
		for c.Request.Context().Err() == nil {
			ln++
			n, countErr := comm.Db.Context(ctx).Where("identifier=?", ne.Identifier).Count(ne)
			if countErr != nil {
				util.RespInternalErr(c, "check identifier uniqueness", countErr)
				return
			}
			if n <= 0 {
				break
			}
			i := 8
			switch {
			case ln >= 9:
				i = 11
			case ln >= 6:
				i = 10
			case ln >= 3:
				i = 9
			}
			ne.Identifier = strings.ToLower(utils.RandomString(i))
		}
		_, err = comm.Db.Context(ctx).InsertOne(ne)
	}
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, ne.Id)
}
func (ArtifactController) rm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	art := &model.TArtifactory{}
	ok := service.GetIdOrAidCtx(c.Request.Context(), id, art)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, art.OrgId)
	if perm.Org() == nil || perm.Org().Deleted == 1 {
		c.String(http.StatusNotFound, "not found org")
		return
	}
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	art.Deleted = 1
	art.DeletedTime = time.Now()
	art.Updated = time.Now()
	_, err := comm.Db.Context(c.Request.Context()).Cols("deleted", "deleted_time", "updated").Where("id=?", art.Id).Update(art)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, art.Id)
}
func (ArtifactController) packageList(c *gin.Context, m *hbtp.Map) {
	repoId := m.GetString("repoId")
	if repoId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	q := m.GetString("q")
	pg, _ := m.GetInt("page")
	var ls []*model.TArtifactPackage
	ses := comm.Db.Context(c.Request.Context()).Where("deleted!=1 and repo_id=?", repoId).OrderBy("aid DESC")
	if q != "" {
		qs := "%" + q + "%"
		ses.And("name like ? or display_name like ?", qs, qs)
	}
	page, err := comm.FindPageCtx(c.Request.Context(), ses, &ls, pg, 20)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	// Batch count versions for all packages to avoid N+1 queries
	pkgIds := make([]string, len(ls))
	for i, v := range ls {
		pkgIds[i] = v.Id
	}
	verCountMap, err := service.BatchCountArtifactVersions(c.Request.Context(), pkgIds)
	if err != nil {
		util.RespInternalErr(c, "batch count versions", err)
		return
	}
	for _, v := range ls {
		v.Verln = verCountMap[v.Id]
	}
	c.JSON(http.StatusOK, page)
}
func (ArtifactController) versionList(c *gin.Context, m *hbtp.Map) {
	packId := m.GetString("packId")
	if packId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	q := m.GetString("q")
	pg, _ := m.GetInt("page")
	var ls []*model.TArtifactVersion
	ses := comm.Db.Context(c.Request.Context()).Where("package_id=?", packId).OrderBy("aid DESC")
	if q != "" {
		qs := "%" + q + "%"
		ses.And("name like ? or display_name like ?", qs, qs)
	}
	page, err := comm.FindPageCtx(c.Request.Context(), ses, &ls, pg, 10)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	/*for _, v := range ls {
		usr, ok := service.GetUserCtx(c.Request.Context(), v.Uid)
		if ok {
			v.Nick = usr.Nick
			v.Avat = usr.Avatar
		}
		e := &model.TArtifactVersion{}
		v.Verln, _ = comm.Db.Context(c.Request.Context()).Where("package_id=?", v.Id).Count(e)
	}*/
	c.JSON(http.StatusOK, page)
}
func (ArtifactController) versionInfos(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	artv := &model.TArtifactVersion{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, id, artv)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	arty := &model.TArtifactory{}
	ok = service.GetIdOrAidCtx(ctx, artv.RepoId, arty)
	if !ok || arty.Deleted == 1 {
		c.String(http.StatusNotFound, "Not Found repo")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, arty.OrgId)
	if !perm.CanRead() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	err := artv.ReadFiles()
	if err != nil {
		// c.String(511, "Files is err")
		// return
		logrus.Debugf("files err:%v", err)
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"info": artv,
		"perm": hbtp.Map{
			"read":  perm.CanRead(),
			"write": perm.CanWrite(),
		},
	})
}
func (ArtifactController) versionUrl(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	pth := m.GetString("path")
	artv := &model.TArtifactVersion{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, id, artv)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	arty := &model.TArtifactory{}
	ok = service.GetIdOrAidCtx(ctx, artv.RepoId, arty)
	if !ok || arty.Deleted == 1 {
		c.String(http.StatusNotFound, "Not Found repo")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, arty.OrgId)
	if !perm.CanDownload() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}

	tms := time.Now().Format(time.RFC3339Nano)
	random := utils.RandomString(20)
	sign := utils.Md5String(artv.Id + tms + random + comm.Cfg.Server.DownToken)
	ul := fmt.Sprintf("%s/api/art/pub/down/%s/%s?times=%s&random=%s&sign=%s",
		comm.Cfg.Server.Host, artv.Id, pth, url.QueryEscape(tms), random, sign)
	c.JSON(http.StatusOK, hbtp.Map{
		"id":     artv.Id,
		"times":  tms,
		"random": random,
		"sign":   sign,
		"url":    ul,
	})
}
func (ArtifactController) versionSave(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	artv := &model.TArtifactVersion{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, id, artv)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	arty := &model.TArtifactory{}
	ok = service.GetIdOrAidCtx(ctx, artv.RepoId, arty)
	if !ok || arty.Deleted == 1 {
		c.String(http.StatusNotFound, "Not Found repo")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, arty.OrgId)
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	artv.Version = strings.TrimSpace(m.GetString("version"))
	artv.Desc = strings.TrimSpace(m.GetString("desc"))
	if m.GetBool("ispre") {
		artv.Preview = 1
	} else {
		artv.Preview = 0
	}
	artv.Updated = time.Now()
	_, err := comm.Db.Context(c.Request.Context()).Cols("version", "desc", "preview", "updated").Where("id=?", artv.Id).Update(artv)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.String(http.StatusOK, artv.Id)
}
func (ArtifactController) versionRm(c *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	artv := &model.TArtifactVersion{}
	ctx := c.Request.Context()
	ok := service.GetIdOrAidCtx(ctx, id, artv)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	arty := &model.TArtifactory{}
	ok = service.GetIdOrAidCtx(ctx, artv.RepoId, arty)
	if !ok || arty.Deleted == 1 {
		c.String(http.StatusNotFound, "Not Found repo")
		return
	}
	lgusr := service.GetMidLgUser(c)
	perm := service.NewOrgPermCtx(c.Request.Context(), lgusr, arty.OrgId)
	if !perm.CanWrite() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	_, err := comm.Db.Context(c.Request.Context()).Where("id=?", artv.Id).Delete(artv)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	fls := filepath.Join(comm.WorkPath, common.PathArtifacts, artv.Id)
	_ = os.RemoveAll(fls)
	c.String(http.StatusOK, artv.Id)
}
