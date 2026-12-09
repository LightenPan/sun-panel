package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitImage(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/image/getList", apiDocker.Image.GetList)
		r.POST("/docker/image/pull", apiDocker.Image.Pull)
		r.POST("/docker/image/remove", apiDocker.Image.Remove)
		r.POST("/docker/image/prune", apiDocker.Image.Prune)
		r.POST("/docker/image/checkUpdate", apiDocker.Image.CheckUpdate)
		r.POST("/docker/image/tag", apiDocker.Image.Tag)
		r.POST("/docker/registry/login", apiDocker.Image.RegistryLogin)
	}
}
