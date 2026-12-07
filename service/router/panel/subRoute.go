package panel

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitSubRoute(router *gin.RouterGroup) {
	subRouteApi := api_v1.ApiGroupApp.ApiPanel.SubRouteApi
	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/panel/subRoute/getList", subRouteApi.GetList)
		r.POST("/panel/subRoute/saveList", subRouteApi.SaveList)
		r.POST("/panel/subRoute/syncIcons", subRouteApi.SyncIcons)
	}
}
