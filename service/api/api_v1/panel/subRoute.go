package panel

import (
	"sun-panel/api/api_v1/common/apiData/panelApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type SubRouteApi struct {
}

// 获取子路由列表
func (a *SubRouteApi) GetList(c *gin.Context) {
	list, err := biz.SubRoute.GetList()
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

// 保存子路由列表（整表覆盖）
func (a *SubRouteApi) SaveList(c *gin.Context) {
	req := panelApiStructs.SubRouteSaveListReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if err := biz.SubRoute.SaveList(req.List); err != nil {
		apiReturn.Error(c, err.Error())
		return
	}

	apiReturn.Success(c)
}

// 将当前用户匹配子路由的桌面卡片图标同步为子路由图标地址
func (a *SubRouteApi) SyncIcons(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	count, err := biz.SubRoute.SyncIcons(userInfo.ID)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"count": count})
}
