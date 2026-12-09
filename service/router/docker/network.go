package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitNetwork(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/network/getList", apiDocker.Network.GetList)
		r.POST("/docker/network/create", apiDocker.Network.Create)
		r.POST("/docker/network/remove", apiDocker.Network.Remove)
		r.POST("/docker/network/connect", apiDocker.Network.Connect)
		r.POST("/docker/network/disconnect", apiDocker.Network.Disconnect)
	}
}
