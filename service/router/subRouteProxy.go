package router

import (
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sun-panel/biz"
	"sun-panel/global"

	"github.com/gin-gonic/gin"
)

const subRouteProxyPrefix = "/app"

// 子路由反向代理
// 访问 /app/{path}/... 时转发到对应的目标服务
func subRouteProxyHandler(c *gin.Context) {
	subPath := strings.TrimPrefix(c.Param("subPath"), "/")
	slug := subPath
	rest := ""
	if index := strings.Index(subPath, "/"); index >= 0 {
		slug = subPath[:index]
		rest = subPath[index:]
	}

	if slug == "" {
		c.String(http.StatusNotFound, "sub-route not found")
		return
	}

	// 拒绝包含 .. 路径段的请求，避免路径穿越
	for _, segment := range strings.Split(subPath, "/") {
		if segment == ".." {
			c.String(http.StatusBadRequest, "invalid sub-route path")
			return
		}
	}

	route, found := biz.SubRoute.FindEnabledByPath(slug)
	if !found {
		c.String(http.StatusNotFound, "sub-route not found")
		return
	}

	// 缺少末尾斜杠时重定向，保证目标应用的相对路径正确
	if rest == "" {
		redirectUrl := subRouteProxyPrefix + "/" + slug + "/"
		if c.Request.URL.RawQuery != "" {
			redirectUrl += "?" + c.Request.URL.RawQuery
		}
		c.Redirect(http.StatusPermanentRedirect, redirectUrl)
		return
	}

	target, err := url.Parse(route.Target)
	if err != nil {
		global.Logger.Errorln("sub-route: invalid target -", route.Path, "-", err)
		c.String(http.StatusBadGateway, "sub-route target unavailable")
		return
	}

	newSubRouteProxy(&route, target, slug, rest).ServeHTTP(c.Writer, c.Request)
}

// 创建子路由反向代理
func newSubRouteProxy(route *biz.SubRouteInfo, target *url.URL, slug string, rest string) *httputil.ReverseProxy {
	prefix := subRouteProxyPrefix + "/" + slug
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

		if len(route.SubFilters) > 0 {
			req.Header.Set("Accept-Encoding", "identity")
			if !route.SubFilterLastModified {
				req.Header.Del("If-None-Match")
				req.Header.Del("If-Modified-Since")
			}
		}

		defaultDirector(req)

		// 拼接转发路径：stripPrefix 时去掉 /app/{slug} 前缀
		if route.StripPrefix {
			req.URL.Path = joinSubRoutePath(target.Path, rest)
		} else {
			req.URL.Path = joinSubRoutePath(target.Path, prefix+rest)
		}
		req.URL.RawPath = ""
		mergeSubRouteQuery(req, target)

		// 转发 Host 与代理相关请求头
		req.Host = target.Host
		if req.Header.Get("X-Forwarded-Host") == "" {
			req.Header.Set("X-Forwarded-Host", originalHost)
		}
		if req.Header.Get("X-Forwarded-Proto") == "" {
			req.Header.Set("X-Forwarded-Proto", originalProto)
		}
		req.Header.Set("X-Forwarded-Prefix", prefix)

		// 本机目标不需要客户端 IP；部分本地网关会把 X-Forwarded-For
		// 视为外部代理请求，从而强制 API key 认证。
		if isLoopbackHost(target.Hostname()) {
			req.Header["X-Forwarded-For"] = nil
		}
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		rewriteSubRouteLocation(resp, target, prefix)
		rewriteSubRouteCookies(resp, target, prefix)
		if len(route.SubFilters) > 0 {
			return applySubFilters(resp, route)
		}
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		global.Logger.Errorln("sub-route proxy error:", prefix, "-", err)
		http.Error(w, "sub-route target unavailable", http.StatusBadGateway)
	}

	return proxy
}

// 将 target 自带的 query（例如 token）合并到转发请求。
// 请求自身的 query 优先，便于调用方临时覆盖。
func mergeSubRouteQuery(req *http.Request, target *url.URL) {
	targetQuery := target.Query()
	if len(targetQuery) == 0 {
		return
	}
	merged := url.Values{}
	for key, values := range targetQuery {
		merged[key] = append([]string(nil), values...)
	}
	for key, values := range req.URL.Query() {
		merged[key] = append([]string(nil), values...)
	}
	req.URL.RawQuery = merged.Encode()
}

// 本机 HTTPS 服务常用自签名证书；仅对 loopback 目标跳过证书校验，
// 远端目标仍使用默认的严格校验。
func newSubRouteTransport(target *url.URL) http.RoundTripper {
	if target.Scheme != "https" || !isLoopbackHost(target.Hostname()) {
		return nil
	}
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil
	}
	transport := base.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	} else {
		transport.TLSClientConfig = transport.TLSClientConfig.Clone()
	}
	transport.TLSClientConfig.InsecureSkipVerify = true
	return transport
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// 拼接 target 基路径与转发路径
func joinSubRoutePath(basePath, requestPath string) string {
	if basePath == "" {
		return requestPath
	}
	return strings.TrimRight(basePath, "/") + requestPath
}

// 改写 Location 响应头
func rewriteSubRouteLocation(resp *http.Response, target *url.URL, prefix string) {
	locations := resp.Header.Values("Location")
	if len(locations) == 0 {
		return
	}

	resp.Header.Del("Location")
	for _, location := range locations {
		resp.Header.Add("Location", rewriteSubRouteLocationValue(location, target, prefix))
	}
}

func rewriteSubRouteLocationValue(location string, target *url.URL, prefix string) string {
	u, err := url.Parse(location)
	if err != nil {
		return location
	}

	// 绝对地址：仅处理指向目标服务同 host 的地址
	if u.Host != "" {
		if !strings.EqualFold(u.Host, target.Host) {
			return location
		}
		path := u.Path
		if path == "" {
			path = "/"
		}
		if !hasSubRoutePrefix(path, prefix) {
			path = prefix + path
		}
		u.Scheme = ""
		u.Host = ""
		u.Path = path
		return u.String()
	}

	// 以 / 开头的相对地址：补充子路由前缀
	if !strings.HasPrefix(u.Path, "/") || hasSubRoutePrefix(u.Path, prefix) {
		return location
	}
	u.Path = prefix + u.Path
	return u.String()
}

// 判断路径是否已带有子路由前缀
func hasSubRoutePrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// 改写 Set-Cookie 响应头
func rewriteSubRouteCookies(resp *http.Response, target *url.URL, prefix string) {
	if len(resp.Header.Values("Set-Cookie")) == 0 {
		return
	}

	cookies := resp.Cookies()
	if len(cookies) == 0 {
		// 解析失败则跳过
		return
	}

	targetHostname := target.Hostname()
	resp.Header.Del("Set-Cookie")
	for _, cookie := range cookies {
		if cookie.Path == "" || cookie.Path == "/" {
			cookie.Path = prefix + "/"
		}
		if cookie.Domain != "" && strings.EqualFold(strings.TrimPrefix(cookie.Domain, "."), targetHostname) {
			cookie.Domain = ""
		}
		resp.Header.Add("Set-Cookie", cookie.String())
	}
}

const maxSubFilterBodySize = 20 << 20

// 按路由配置的 sub_filter 规则替换响应内容
func applySubFilters(resp *http.Response, route *biz.SubRouteInfo) error {
	if resp.Request != nil && resp.Request.Method == http.MethodHead {
		return nil
	}
	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotModified || resp.StatusCode == http.StatusPartialContent {
		return nil
	}
	encoding := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Encoding")))
	if encoding != "" && encoding != "identity" {
		return nil
	}

	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if contentType == "text/event-stream" || strings.HasPrefix(contentType, "multipart/") || contentType == "application/octet-stream" {
		return nil
	}
	if !matchesSubFilterContentType(contentType, route.SubFilterTypes) {
		return nil
	}
	if resp.ContentLength > maxSubFilterBodySize {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSubFilterBodySize+1))
	if err != nil {
		return err
	}
	if len(body) > maxSubFilterBodySize {
		resp.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), resp.Body))
		return nil
	}
	_ = resp.Body.Close()

	content := string(body)
	for _, filter := range route.SubFilters {
		// CSS 的 url()/@import 规则使用大小写敏感匹配，避免命中 JS 的 new URL(/regex/)
		caseSensitive := filter.CaseSensitive ||
			strings.HasPrefix(filter.From, "url(") ||
			strings.HasPrefix(filter.From, "@import")
		content = replaceSubFilter(content, filter.From, filter.To, route.SubFilterOnce, caseSensitive)
	}

	newBody := []byte(content)
	resp.Body = io.NopCloser(bytes.NewReader(newBody))
	resp.ContentLength = int64(len(newBody))
	resp.TransferEncoding = nil
	resp.Header.Del("Transfer-Encoding")
	resp.Header.Set("Content-Length", strconv.Itoa(len(newBody)))
	resp.Header.Del("ETag")
	resp.Header.Del("Content-MD5")
	// 改写后的响应内容与目标原始内容不同，不能继续使用 immutable 缓存。
	resp.Header.Set("Cache-Control", "no-cache")
	if !route.SubFilterLastModified {
		resp.Header.Del("Last-Modified")
	}
	return nil
}

func matchesSubFilterContentType(contentType string, types []string) bool {
	if len(types) == 0 {
		return contentType == "text/html"
	}
	for _, value := range types {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "*" || value == contentType {
			return true
		}
	}
	return false
}

// 默认大小写不敏感替换；CSS 规则可指定大小写敏感
func replaceSubFilter(content, from, to string, once bool, caseSensitive bool) string {
	if from == "" {
		return content
	}
	pattern := regexp.QuoteMeta(from)
	if !caseSensitive {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return content
	}
	if once {
		loc := re.FindStringIndex(content)
		if loc == nil {
			return content
		}
		return content[:loc[0]] + to + content[loc[1]:]
	}
	return re.ReplaceAllStringFunc(content, func(string) string {
		return to
	})
}
