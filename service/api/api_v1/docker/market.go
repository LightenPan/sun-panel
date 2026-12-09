package docker

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// Market is the admin-only Docker application market API.
type Market struct {
}

var marketLogoHosts = map[string]bool{
	"raw.githubusercontent.com":    true,
	"cdn.simpleicons.org":          true,
	"djeqr6to3dedg.cloudfront.net": true,
}

// Logo proxies allow-listed public market logos so browsers can load them from
// the same origin even when the original host is not directly reachable.
func (a *Market) Logo(c *gin.Context) {
	rawURL := strings.TrimSpace(c.Query("url"))
	parsed, err := url.Parse(rawURL)
	if err != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		!marketLogoHosts[strings.ToLower(parsed.Hostname())] {
		c.String(http.StatusBadRequest, "invalid logo url")
		return
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid logo request")
		return
	}
	req.Header.Set("User-Agent", "Sun-Panel")
	resp, err := client.Do(req)
	if err != nil {
		c.String(http.StatusBadGateway, "logo request failed")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.String(http.StatusBadGateway, "logo request failed")
		return
	}
	contentType := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.HasPrefix(contentType, "image/") {
		c.String(http.StatusUnsupportedMediaType, "invalid logo content")
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		c.String(http.StatusBadGateway, "logo read failed")
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, contentType, body)
}

// GetCategories returns the public Docker Hub categories.
func (a *Market) GetCategories(c *gin.Context) {
	list, err := biz.DockerMarket.GetCategories()
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

// Search searches Docker Hub repositories, optionally filtered by category.
func (a *Market) Search(c *gin.Context) {
	req := dockerApiStructs.MarketSearchReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	resp, err := biz.DockerMarket.Search(req.Query, req.Category, req.Page, req.PageSize)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, resp)
}

// Detail returns repository details and tags.
func (a *Market) Detail(c *gin.Context) {
	req := dockerApiStructs.MarketDetailReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	resp, err := biz.DockerMarket.Detail(req.Repo)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, resp)
}

// Prepare starts an async job that pulls an image and inspects its config.
func (a *Market) Prepare(c *gin.Context) {
	req := dockerApiStructs.MarketPrepareReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	jobID, err := biz.DockerMarket.Prepare(req.Repo, req.Tag)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"jobId": jobID})
}

// Install starts an async job that creates and starts a market container.
func (a *Market) Install(c *gin.Context) {
	req := dockerApiStructs.MarketInstallReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	jobID, err := biz.DockerMarket.Install(req)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, gin.H{"jobId": jobID})
}

// JobStatus returns the status of an async prepare/install job.
func (a *Market) JobStatus(c *gin.Context) {
	req := dockerApiStructs.MarketJobStatusReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	resp, err := biz.DockerMarket.JobStatus(req.JobID)
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessData(c, resp)
}

// Installed lists containers created by the market.
func (a *Market) Installed(c *gin.Context) {
	list, err := biz.DockerMarket.Installed()
	if err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.SuccessListData(c, list, int64(len(list)))
}

// Start starts an installed market container.
func (a *Market) Start(c *gin.Context) {
	req := dockerApiStructs.MarketIDReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if err := biz.DockerMarket.StartContainer(req.ID); err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

// Stop stops an installed market container.
func (a *Market) Stop(c *gin.Context) {
	req := dockerApiStructs.MarketIDReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if err := biz.DockerMarket.StopContainer(req.ID); err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

// Remove removes an installed market container.
func (a *Market) Remove(c *gin.Context) {
	req := dockerApiStructs.MarketRemoveReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	force := true
	if req.Force != nil {
		force = *req.Force
	}

	if err := biz.DockerMarket.RemoveContainer(req.ID, force); err != nil {
		apiReturn.Error(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
