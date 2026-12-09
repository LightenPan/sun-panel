package router

import (
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sun-panel/biz"
	"sun-panel/global"

	"github.com/gin-gonic/gin"
)

// 子域名模式中间件：按 Host 匹配子路由，根路径原样转发
func subdomainProxyMiddleware(c *gin.Context) {
	host := normalizeSubdomainRequestHost(c.Request.Host)
	if host == "" {
		c.Next()
		return
	}

	route, found := biz.SubRoute.FindEnabledSubdomainByHost(host)
	if !found {
		c.Next()
		return
	}

	target, err := url.Parse(route.Target)
	if err != nil || target.Scheme == "" || target.Host == "" {
		global.Logger.Errorln("subdomain: invalid target -", route.Host, "-", err)
		c.String(http.StatusBadGateway, "sub-domain target unavailable")
		c.Abort()
		return
	}

	newSubdomainProxy(&route, target).ServeHTTP(c.Writer, c.Request)
	c.Abort()
}

func normalizeSubdomainRequestHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(host, ".")
}

func newSubdomainProxy(route *biz.SubRouteInfo, target *url.URL) *httputil.ReverseProxy {
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = newSubRouteTransport(target)
	defaultDirector := proxy.Director

	// 支持 SSE / 流式响应
	proxy.FlushInterval = -1

	proxy.Director = func(req *http.Request) {
		originalHost := req.Host
		originalProto := "http"
		if req.TLS != nil {
			originalProto = "https"
		}
		if value := req.Header.Get("X-Forwarded-Proto"); value != "" {
			originalProto = value
		}

		defaultDirector(req)

		// 目标应用看到公开子域名 Host，便于生成正确的绝对地址
		req.Host = originalHost
		if req.Header.Get("X-Forwarded-Host") == "" {
			req.Header.Set("X-Forwarded-Host", originalHost)
		}
		if req.Header.Get("X-Forwarded-Proto") == "" {
			req.Header.Set("X-Forwarded-Proto", originalProto)
		}
		mergeSubRouteQuery(req, target)

		// 与路径模式一致：本机目标省略 X-Forwarded-For，避免本地网关
		// 将请求识别为外部代理请求而强制 API key 认证。
		if isLoopbackHost(target.Hostname()) {
			req.Header["X-Forwarded-For"] = nil
		}
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		rewriteSubdomainLocation(resp, target)
		rewriteSubdomainCookies(resp, target)
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		global.Logger.Errorln("subdomain proxy error:", route.Host, "-", err)
		http.Error(w, "sub-domain target unavailable", http.StatusBadGateway)
	}

	return proxy
}

func rewriteSubdomainLocation(resp *http.Response, target *url.URL) {
	locations := resp.Header.Values("Location")
	if len(locations) == 0 {
		return
	}
	resp.Header.Del("Location")
	for _, location := range locations {
		resp.Header.Add("Location", rewriteSubdomainLocationValue(location, target))
	}
}

func rewriteSubdomainLocationValue(location string, target *url.URL) string {
	u, err := url.Parse(location)
	if err != nil {
		return location
	}
	// 相对地址（含 /path）无需处理
	if u.Host == "" {
		return location
	}
	// 仅把指向目标内部 host 的绝对地址转为相对地址
	if !strings.EqualFold(u.Host, target.Host) {
		return location
	}
	u.Scheme = ""
	u.Host = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String()
}

func rewriteSubdomainCookies(resp *http.Response, target *url.URL) {
	if len(resp.Header.Values("Set-Cookie")) == 0 {
		return
	}
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		return
	}
	targetHostname := target.Hostname()
	resp.Header.Del("Set-Cookie")
	for _, cookie := range cookies {
		// 子域名模式下保持 Path（通常是 /）；只清掉指向目标内部 host 的 Domain
		if cookie.Domain != "" && strings.EqualFold(strings.TrimPrefix(cookie.Domain, "."), targetHostname) {
			cookie.Domain = ""
		}
		resp.Header.Add("Set-Cookie", cookie.String())
	}
}
