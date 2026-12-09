package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitCompose(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/compose/getList", apiDocker.Compose.GetList)
		r.POST("/docker/compose/action", apiDocker.Compose.Action)
		r.POST("/docker/compose/logs", apiDocker.Compose.Logs)
	}
}
