package controller

import (
	"gotest/internal/service"
	"gotest/internal/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func (c *Controller) IsOpenGame() bool {
	return true
}

func (c *Controller) checkLogin() bool {
	return true
}

type Controller struct {
	routes map[string]map[string]gin.HandlerFunc
}

func NewController() *Controller {
	ctl := &Controller{
		routes: make(map[string]map[string]gin.HandlerFunc),
	}
	userService := service.NewUserService(service.NewOnlineService())
	// activityService := service.NewActivityService()

	ctl.Register("User", "login", NewUserController(userService).Login)
	// ctl.Register("Activity", "", NewActivityController(activityService).HandleLogin)

	return ctl
}
func (c *Controller) Register(controllerName, actionName string, handler gin.HandlerFunc) {
	if _, exists := c.routes[controllerName]; !exists {
		c.routes[controllerName] = make(map[string]gin.HandlerFunc)
	}
	c.routes[controllerName][actionName] = handler
}
func (ctl *Controller) Initialize() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取 action 参数
		action := c.PostForm("action")
		if action == "" {
			utils.FailWithMessage("missing action parameter", c)
			c.Abort()
			return
		}
		ac := strings.Split(action, ".")
		if len(ac) < 2 {
			utils.FailWithMessage("invalid action format, standard: controller.action", c)
			c.Abort()
			return
		}

		controllerName := ac[0]
		actionName := ac[1]

		if actions, ok := ctl.routes[controllerName]; ok {
			if handler, exist := actions[actionName]; exist {
				handler(c)
				c.Abort()
				return
			}
		}

		// 4. 找不到对应的路由，返回 404
		utils.FailWithMessage("action route not found: "+action, c)
		c.Abort()
	}
}
