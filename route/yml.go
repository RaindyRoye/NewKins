package route

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gokins/gokins/engine"
	"github.com/gokins/gokins/model"
	"github.com/gokins/gokins/util"
	"xorm.io/xorm"
)

// YmlController handles YAML template and plugin listing endpoints.
type YmlController struct {
	db *xorm.Engine
}

// NewYmlController creates a new YmlController with injected dependencies.
func NewYmlController(db *xorm.Engine) *YmlController {
	return &YmlController{db: db}
}

func (YmlController) GetPath() string {
	return "/api/yml"
}
func (c *YmlController) Routes(g gin.IRoutes) {
	g.POST("/templates", util.GinReqParseJson(c.templates))
	g.POST("/plugins", util.GinReqParseJson(c.plugins))
}
func (c *YmlController) templates(gc *gin.Context) {
	ls := make([]*model.TYmlTemplate, 0)
	if err := c.db.Context(gc.Request.Context()).Where("deleted != 1").Find(&ls); err != nil {
		util.RespInternalErr(gc, "query yml templates", err)
		return
	}
	gc.JSON(http.StatusOK, ls)
}

func (c *YmlController) plugins(gc *gin.Context) {
	const conts = `
  - step: %PLUGIN_NAME%
    displayName: xxx
    name: xxx
    commands:
      - echo hello world`
	ls := make([]*model.TYmlPlugin, 0)
	if err := c.db.Context(gc.Request.Context()).Where("deleted != 1").Find(&ls); err != nil {
		util.RespInternalErr(gc, "query yml plugins", err)
		return
	}
	plugs := engine.Mgr.Plugins()
	for i, v := range plugs {
		ls = append(ls, &model.TYmlPlugin{
			Aid:        int64(1000 + i),
			Name:       v,
			YmlContent: strings.ReplaceAll(conts, "%PLUGIN_NAME%", v),
		})
	}
	gc.JSON(http.StatusOK, ls)
}
