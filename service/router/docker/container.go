package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitContainer(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker

	// 登录模式（可以获取docker列表，可以控制容器）
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/container/getList", apiDocker.Container.GetList)
		r.POST("/docker/container/execSwitchActionByContainerID", apiDocker.Container.ExecSwitchActionByContainerID)
		r.POST("/docker/container/getContainerIDByName", apiDocker.Container.GetContainerIDByName)
		r.POST("/docker/container/getDetail", apiDocker.Container.GetDetail)
		r.POST("/docker/container/action", apiDocker.Container.Action)
		r.POST("/docker/container/rename", apiDocker.Container.Rename)
		r.POST("/docker/container/logs", apiDocker.Container.Logs)
		r.POST("/docker/container/create", apiDocker.Container.Create)
		r.POST("/docker/container/recreate", apiDocker.Container.Recreate)
		r.POST("/docker/container/files/list", apiDocker.Container.FilesList)
		r.POST("/docker/container/files/mkdir", apiDocker.Container.FilesMkdir)
		r.POST("/docker/container/files/rename", apiDocker.Container.FilesRename)
		r.POST("/docker/container/files/delete", apiDocker.Container.FilesDelete)
		r.POST("/docker/container/files/read", apiDocker.Container.FilesRead)
		r.POST("/docker/container/files/write", apiDocker.Container.FilesWrite)
	}

	// WebSocket terminals authenticate with the cToken query parameter because
	// browsers cannot attach custom headers to a WebSocket handshake.
	router.GET("/docker/container/exec", apiDocker.Container.ExecWebSocket)

	// 公开模式（仅可以获取容器的状态）
	pm := router.Group("", middleware.PublicModeInterceptor)
	{
		pm.POST("/docker/container/getContainerStatus", apiDocker.Container.GetContainerStatus)
		pm.POST("/docker/container/getContainersStats", apiDocker.Container.GetContainersState)
	}

}
