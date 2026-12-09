package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Volume struct{}

func (a *Volume) GetList(c *gin.Context) {
	list, err := biz.DockerManage.ListVolumes()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

func (a *Volume) Create(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.VolumeCreateReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.CreateVolume(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Volume) Remove(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.VolumeRemoveReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.RemoveVolume(req.Name, req.Force); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Volume) Prune(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	data, err := biz.DockerManage.PruneVolumes()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}
