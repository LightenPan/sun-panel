package openness

import (
	"net/http"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"

	"github.com/gin-gonic/gin"
)

type Openness struct {
}

func (p *Openness) ProIsExpired(c *gin.Context) {
	apiReturn.SuccessData(c, gin.H{
		"isExpired":    biz.ProAuth.ProIsExpired(),
		"hideProBadge": biz.ProAuth.GetHideProBadgeStatus(),
	})
}

// 子路由目标的最新 favicon（公开，供桌面卡片图片使用）
func (p *Openness) SubRouteIcon(c *gin.Context) {
	path := strings.TrimSpace(c.Query("path"))
	if path == "" {
		c.Redirect(http.StatusFound, "/favicon.ico")
		return
	}

	data, contentType, err := biz.SubRoute.GetIcon(path)
	if err != nil {
		c.Redirect(http.StatusFound, "/favicon.ico")
		return
	}

	c.Header("Cache-Control", "public, max-age=300")
	c.Data(http.StatusOK, contentType, data)
}
