package docker

import (
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func (a *Container) GetDetail(c *gin.Context) {
	req := dockerApiStructs.MarketIDReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.GetContainerDetail(req.ID)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) Action(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerActionReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ContainerAction(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) Rename(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerRenameReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.RenameContainer(req.ID, req.Name); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Container) Logs(c *gin.Context) {
	req := dockerApiStructs.ContainerLogsReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ContainerLogs(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) Create(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerCreateReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.CreateContainer(req)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) Recreate(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerRecreateReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.RecreateContainer(req.ID, req.PullImage)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) FilesList(c *gin.Context) {
	req := dockerApiStructs.ContainerFileListReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ListContainerFiles(req.ID, req.Path)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) FilesMkdir(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerFileMkdirReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.MakeContainerDirectory(req.ID, req.Path); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Container) FilesRename(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerFileRenameReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.RenameContainerPath(req.ID, req.Path, req.NewName); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Container) FilesDelete(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerFileDeleteReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.DeleteContainerPath(req.ID, req.Path, req.Recursive); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

func (a *Container) FilesRead(c *gin.Context) {
	req := dockerApiStructs.ContainerFileReadReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	data, err := biz.DockerManage.ReadContainerFile(req.ID, req.Path)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, data)
}

func (a *Container) FilesWrite(c *gin.Context) {
	if !ensureDockerWriteAllowed(c) {
		return
	}
	req := dockerApiStructs.ContainerFileWriteReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if err := biz.DockerManage.WriteContainerFile(req); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
