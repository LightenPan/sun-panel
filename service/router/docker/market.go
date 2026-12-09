package docker

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitMarket(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker

	router.GET("/docker/market/logo", apiDocker.Market.Logo)

	// Docker market is only available to administrators.
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/market/categories", apiDocker.Market.GetCategories)
		r.POST("/docker/market/search", apiDocker.Market.Search)
		r.POST("/docker/market/detail", apiDocker.Market.Detail)
		r.POST("/docker/market/prepare", apiDocker.Market.Prepare)
		r.POST("/docker/market/install", apiDocker.Market.Install)
		r.POST("/docker/market/jobStatus", apiDocker.Market.JobStatus)
		r.POST("/docker/market/installed", apiDocker.Market.Installed)
		r.POST("/docker/market/start", apiDocker.Market.Start)
		r.POST("/docker/market/stop", apiDocker.Market.Stop)
		r.POST("/docker/market/remove", apiDocker.Market.Remove)
	}
}
