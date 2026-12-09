package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitVolume(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/volume/getList", apiDocker.Volume.GetList)
		r.POST("/docker/volume/create", apiDocker.Volume.Create)
		r.POST("/docker/volume/remove", apiDocker.Volume.Remove)
		r.POST("/docker/volume/prune", apiDocker.Volume.Prune)
	}
}
