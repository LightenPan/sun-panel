package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type System struct{}

func (a *System) Info(c *gin.Context) {
	data, err := biz.DockerManage.SystemInfo()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *System) Prune(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.SystemPruneReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.SystemPrune(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}
