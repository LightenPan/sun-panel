package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitEvents(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/events/list", apiDocker.Events.GetList)
	}
}
