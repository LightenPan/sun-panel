package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Compose struct{}

func (a *Compose) GetList(c *gin.Context) {
	list, err := biz.DockerManage.ListComposeProjects()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

func (a *Compose) Action(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ComposeActionReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ComposeAction(req.Name, req.Action)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"results": data})
}

func (a *Compose) Logs(c *gin.Context) {
	req := dockerApiStructs.ComposeLogsReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ComposeLogs(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}
