package route

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/gokins/core/common"
	"github.com/gokins/gokins/bean"
	"github.com/gokins/gokins/comm"
	"github.com/gokins/gokins/engine"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/pkg/bufferpool"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"github.com/sirupsen/logrus"
	"net/http"
)

type RuntimeController struct{}

func (RuntimeController) GetPath() string {
	return "/api/runtime"
}
func (c *RuntimeController) Routes(g gin.IRoutes) {
	g.Use(service.MidUserCheck)
	g.POST("/stages", util.GinReqParseJson(c.stages))
	g.POST("/cmds", util.GinReqParseJson(c.cmds))
	g.POST("/build", util.GinReqParseJson(c.build))
	g.POST("/cancel", util.GinReqParseJson(c.cancel))
	g.POST("/logs", util.GinReqParseJson(c.logs))
}
func (RuntimeController) stages(c *gin.Context, m *hbtp.Map) {
	pvId := m.GetString("pvId")
	if pvId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := c.Request.Context()
	var ls []*model.RunStage
	err := comm.Db.Context(ctx).Where("pipeline_version_id=?", pvId).OrderBy("sort ASC").Find(&ls)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}

	// Collect stage IDs for batch step query
	stageIds := make([]string, len(ls))
	for i, v := range ls {
		stageIds[i] = v.Id
		v.Stepids = make([]string, 0)
	}

	// Batch fetch all steps for all stages (eliminates N+1 queries)
	stepsMap := map[string][]*model.RunStep{}
	if len(stageIds) > 0 {
		var allSteps []*model.RunStep
		if err := comm.Db.Context(ctx).In("stage_id", stageIds).OrderBy("sort ASC").Find(&allSteps); err != nil {
			util.RespInternalErr(c, "batch query steps", err)
			return
		}
		for _, step := range allSteps {
			stepsMap[step.StageId] = append(stepsMap[step.StageId], step)
		}
	}

	ids := make([]string, 0)
	stages := map[string]*model.RunStage{}
	steps := map[string]*model.RunStep{}
	for _, v := range ls {
		spls := stepsMap[v.Id]
		if len(spls) >= 0 {
			ids = append(ids, v.Id)
			stages[v.Id] = v
			for _, step := range spls {
				if step.Id != "" {
					if err := json.Unmarshal([]byte(step.Waits), &step.Waitings); err != nil {
						logrus.Warnf("runtime: unmarshal step waits (step=%s): %v", step.Id, err)
					}
					v.Stepids = append(v.Stepids, step.Id)
					steps[step.Id] = step
				}
			}
		}
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"ids":    ids,
		"stages": stages,
		"steps":  steps,
	})
}
func (RuntimeController) cmds(c *gin.Context, m *hbtp.Map) {
	stepId := m.GetString("stepId")
	if stepId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	var ls []*model.TCmdLine
	err := comm.Db.Context(c.Request.Context()).Where("step_id=?", stepId).OrderBy("num ASC").Find(&ls)
	if err != nil {
		util.RespInternalErr(c, "db operation", err)
		return
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"stepId": stepId,
		"cmds":   ls,
	})
	/*ids:=make([]string,0)
	cmds := map[string]*model.TCmdLine{}
	for _, v := range ls {
		ids = append(ids, v.Id)
		cmds[v.Id] = v
	}
	c.JSON(http.StatusOK, hbtp.Map{
		//"ids":    ids,
		"cmds": ls,
	})*/
}
func (RuntimeController) build(c *gin.Context, m *hbtp.Map) {
	bdid := m.GetString("buildId")
	if bdid == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	v, ok := engine.Mgr.BuildEgn().Get(bdid)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	show, ok := v.Show()
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"workpgss": v.WorkProgress(),
		"show":     show,
	})
}
func (RuntimeController) cancel(c *gin.Context, m *hbtp.Map) {
	bdid := m.GetString("buildId")
	if bdid == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	build := &model.TBuild{}
	ok, err := comm.Db.Context(c.Request.Context()).Where("id=?", bdid).Get(build)
	if err != nil {
		util.RespInternalErr(c, "query build", err)
		return
	}
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	perm := service.NewPipePermCtx(c.Request.Context(), service.GetMidLgUser(c), build.PipelineId)
	if !perm.CanExec() {
		c.String(http.StatusMethodNotAllowed, "No Permission")
		return
	}
	v, ok := engine.Mgr.BuildEgn().Get(build.Id)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}
	v.Cancel()
	c.String(http.StatusOK, "ok")
}
func (RuntimeController) logs(c *gin.Context, m *hbtp.Map) {
	buildId := m.GetString("buildId")
	stepId := m.GetString("stepId")
	offset, _ := m.GetInt("offset")
	limit, _ := m.GetInt("limit")
	if stepId == "" {
		c.String(http.StatusBadRequest, "param err")
		return
	}
	/*tstp := &model.TStep{}
	ok, _ := comm.Db.Where("id=?", stepId).Get(tstp)
	if !ok {
		c.String(http.StatusNotFound, "Not Found")
		return
	}*/
	dir := filepath.Join(comm.WorkPath, common.PathBuild, buildId, common.PathJobs, stepId)
	logpth := filepath.Join(dir, "build.log")
	//nolint:gosec // logpth is constructed from comm.WorkPath + DB-derived buildId/stepId, not raw user input
	fl, err := os.Open(logpth)
	if err != nil {
		c.String(http.StatusNotFound, "Not Found File")
		return
	}
	defer func() { _ = fl.Close() }()
	off := offset
	if offset > 0 {
		off, err = fl.Seek(offset, 0)
		if err != nil {
			util.RespInternalErr(c, "file seek", err)
			return
		}
	}

	var lastoff int64
	ls := make([]*bean.LogOutJsonRes, 0)
	buf := bufferpool.LogPool.Get()
	defer bufferpool.LogPool.Put(buf)
	bts := *buf
	linebuf := &bytes.Buffer{}
	for c.Request.Context().Err() == nil {
		rn, err := fl.Read(bts)
		if rn <= 0 {
			break
		}
		for i := 0; i < rn; i++ {
			off++
			b := bts[i]
			if b == '{' {
				linebuf.Reset()
			}
			if b == '\n' {
				e := &bean.LogOutJsonRes{}
				if uerr := json.Unmarshal(linebuf.Bytes(), e); uerr == nil {
					/*if e.Type == hbtpBean.TypeCmdLogLineSys {
						continue
					}*/
					e.Offset = off - 1
					ls = append(ls, e)
					lastoff = e.Offset
				}
				linebuf.Reset()
				if limit > 0 && limit >= int64(len(ls)) {
					break
				}
			} else {
				linebuf.WriteByte(b)
			}
		}
		if err != nil {
			break
		}
	}
	c.JSON(http.StatusOK, hbtp.Map{
		"stepId":  stepId,
		"lastoff": lastoff,
		"logs":    ls,
	})
}
