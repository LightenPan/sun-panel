package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Events struct{}

func (a *Events) GetList(c *gin.Context) {
	req := dockerApiStructs.DockerEventsReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	list, err := biz.DockerManage.ListEvents(req.Since, req.Until, req.Limit)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, dockerApiStructs.DockerEventsResp{Events: list})
}
