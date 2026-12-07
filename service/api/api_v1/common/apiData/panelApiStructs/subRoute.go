package panelApiStructs

import "sun-panel/biz"

// 子路由列表保存请求
type SubRouteSaveListReq struct {
	List []biz.SubRouteInfo `json:"list"`
}
