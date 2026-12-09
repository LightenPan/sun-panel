package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Network struct{}

func (a *Network) GetList(c *gin.Context) {
	list, err := biz.DockerManage.ListNetworks()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

func (a *Network) Create(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.NetworkCreateReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	id, err := biz.DockerManage.CreateNetwork(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"id": id})
}

func (a *Network) Remove(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.NetworkIDReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.RemoveNetwork(req.ID); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Network) Connect(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.NetworkConnectReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.ConnectNetwork(req); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Network) Disconnect(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.NetworkDisconnectReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.DisconnectNetwork(req); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
