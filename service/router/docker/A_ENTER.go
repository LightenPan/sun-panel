package docker

import "github.com/gin-gonic/gin"

func Init(routerGroup *gin.RouterGroup) {
	InitContainer(routerGroup)
	InitMarket(routerGroup)
	InitImage(routerGroup)
	InitNetwork(routerGroup)
	InitVolume(routerGroup)
	InitSystem(routerGroup)
	InitCompose(routerGroup)
	InitEvents(routerGroup)
}
