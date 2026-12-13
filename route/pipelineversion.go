package route

import (
	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/service"
	"github.com/gokins/gokins/util"
	hbtp "github.com/mgr9525/HyperByte-Transfer-Protocol"
	"net/http"
	"xorm.io/xorm"
)

// PipelineVersionController handles pipeline version operations.
type PipelineVersionController struct {
	db *xorm.Engine
}

// NewPipelineVersionController creates a new PipelineVersionController with injected dependencies.
func NewPipelineVersionController(db *xorm.Engine) *PipelineVersionController {
	return &PipelineVersionController{db: db}
}

func (PipelineVersionController) GetPath() string {
	return "/api/pipelineVersion"
}
func (c *PipelineVersionController) Routes(g gin.IRoutes) {
	g.Use(service.MidUserCheck)
	g.POST("/delete", util.GinReqParseJson(c.delete))
}

func (c *PipelineVersionController) delete(gc *gin.Context, m *hbtp.Map) {
	id := m.GetString("id")
	if id == "" {
		gc.String(http.StatusBadRequest, "param err")
		return
	}
	ctx := gc.Request.Context()
	tpv := &model.TPipelineVersion{}
	ok, err := c.db.Context(ctx).Where("id = ? ", id).Get(tpv)
	if err != nil {
		util.RespInternalErr(gc, "query pipeline version", err)
		return
	}
	if !ok {
		gc.String(http.StatusNotFound, "not found pipe_var")
		return
	}
	perm := service.NewPipePermCtx(gc.Request.Context(), service.GetMidLgUser(gc), tpv.PipelineId)
	if perm.Pipeline() == nil {
		gc.String(http.StatusNotFound, "not found pipe")
		return
	}
	if !perm.CanWrite() {
		gc.String(http.StatusMethodNotAllowed, "no permission")
		return
	}
	tpv.Deleted = 1
	_, err = c.db.Context(ctx).Cols("deleted").Where("id = ?", tpv.Id).Update(tpv)
	if err != nil {
		util.RespInternalErr(gc, "db operation", err)
		return
	}
	gc.String(http.StatusOK, "ok")
}
