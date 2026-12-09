package biz

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"sun-panel/global"
	"sun-panel/models"
	"sun-panel/models/datatype"

	"github.com/PuerkitoBio/goquery"
)

const (
	subRouteIconCacheTTL  = 10 * time.Minute
	subRouteIconMaxSize   = 1024 * 1024
	subRouteIconUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
)

type subRouteIconEntry struct {
	data        []byte
	contentType string
	expire      time.Time
}

var subRouteIconCache = struct {
	sync.Mutex
	items map[string]subRouteIconEntry
}{items: make(map[string]subRouteIconEntry)}

// FindEnabledAnyByPath 按 path 查找启用的子路由（路径/子域名模式均可）。
func (s *SubRouteType) FindEnabledAnyByPath(path string) (SubRouteInfo, bool) {
	list, err := s.GetList()
	if err != nil {
		return SubRouteInfo{}, false
	}
	for i := range list {
		if list[i].Enabled && list[i].Path == path {
			return list[i], true
		}
	}
	return SubRouteInfo{}, false
}

// SubRouteIconURL 返回桌面卡片使用的稳定图标地址。
func SubRouteIconURL(path string) string {
	return "/api/openness/subRoute/icon?path=" + url.QueryEscape(path)
}

// GetIcon 获取子路由目标的 favicon，并缓存一段时间。
func (s *SubRouteType) GetIcon(path string) ([]byte, string, error) {
	route, ok := s.FindEnabledAnyByPath(path)
	if !ok {
		return nil, "", errors.New("sub-route not found")
	}

	key := route.ID + "|" + route.Target
	subRouteIconCache.Lock()
	if entry, ok := subRouteIconCache.items[key]; ok && time.Now().Before(entry.expire) {
		data, contentType := entry.data, entry.contentType
		subRouteIconCache.Unlock()
		return data, contentType, nil
	}
	subRouteIconCache.Unlock()

	data, contentType, err := fetchSubRouteIcon(route.Target)
	if err != nil {
		return nil, "", err
	}

	subRouteIconCache.Lock()
	if len(subRouteIconCache.items) > 200 {
		now := time.Now()
		for k, entry := range subRouteIconCache.items {
			if now.After(entry.expire) {
				delete(subRouteIconCache.items, k)
			}
		}
	}
	subRouteIconCache.items[key] = subRouteIconEntry{
		data:        data,
		contentType: contentType,
		expire:      time.Now().Add(subRouteIconCacheTTL),
	}
	subRouteIconCache.Unlock()
	return data, contentType, nil
}

func fetchSubRouteIcon(target string) ([]byte, string, error) {
	iconURLs := make([]string, 0, 3)
	if iconURL := discoverSubRouteFavicon(target); iconURL != "" {
		iconURLs = append(iconURLs, iconURL)
	}
	for _, fallback := range fallbackFaviconURLs(target) {
		if fallback != "" && !containsString(iconURLs, fallback) {
			iconURLs = append(iconURLs, fallback)
		}
	}

	for _, iconURL := range iconURLs {
		data, contentType, err := downloadSubRouteIcon(iconURL)
		if err == nil {
			return data, contentType, nil
		}
	}
	return nil, "", errors.New("failed to fetch favicon")
}

func discoverSubRouteFavicon(target string) string {
	client := newSubRouteIconClient(target, 8*time.Second)
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", subRouteIconUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return ""
	}

	href := ""
	doc.Find("link").EachWithBreak(func(_ int, s *goquery.Selection) bool {
		rel, _ := s.Attr("rel")
		value, _ := s.Attr("href")
		if strings.Contains(strings.ToLower(rel), "icon") && strings.TrimSpace(value) != "" {
			href = strings.TrimSpace(value)
			return false
		}
		return true
	})
	if href == "" {
		return ""
	}

	base, err := url.Parse(target)
	if err != nil {
		return ""
	}
	// 子路径应用（例如 /deepseek-chat）的相对图标应基于该目录解析。
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

func fallbackFaviconURLs(target string) []string {
	u, err := url.Parse(target)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil
	}

	origin := u.Scheme + "://" + u.Host
	urls := make([]string, 0, 2)
	basePath := strings.TrimRight(u.Path, "/")
	if basePath != "" {
		urls = append(urls, origin+basePath+"/favicon.ico")
	}
	urls = append(urls, origin+"/favicon.ico")
	return urls
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func downloadSubRouteIcon(iconURL string) ([]byte, string, error) {
	client := newSubRouteIconClient(iconURL, 10*time.Second)
	req, err := http.NewRequest(http.MethodGet, iconURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", subRouteIconUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("favicon returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, subRouteIconMaxSize+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) > subRouteIconMaxSize {
		return nil, "", errors.New("favicon is too large")
	}
	if len(body) == 0 {
		return nil, "", errors.New("favicon is empty")
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if contentType == "" || strings.HasPrefix(strings.ToLower(contentType), "text/") {
		contentType = http.DetectContentType(body)
	}
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		return nil, "", errors.New("favicon is not an image")
	}
	return body, contentType, nil
}

// 本机 HTTPS 服务常用自签名证书；仅对 loopback 目标跳过证书校验，
// 与子路由代理的行为保持一致。
func newSubRouteIconClient(target string, timeout time.Duration) *http.Client {
	client := &http.Client{Timeout: timeout}
	u, err := url.Parse(target)
	if err != nil || u.Scheme != "https" || !isLoopbackHost(u.Hostname()) {
		return client
	}
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return client
	}
	transport := base.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	} else {
		transport.TLSClientConfig = transport.TLSClientConfig.Clone()
	}
	transport.TLSClientConfig.InsecureSkipVerify = true
	client.Transport = transport
	return client
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// SyncIcons 将当前用户匹配子路由的桌面卡片图标更新为稳定的子路由图标地址。
func (s *SubRouteType) SyncIcons(userID uint) (int64, error) {
	list, err := s.GetList()
	if err != nil {
		return 0, err
	}

	var total int64
	for _, route := range list {
		if !route.Enabled {
			continue
		}
		iconJSON, err := json.Marshal(datatype.ItemIconIconInfo{
			ItemType: datatype.ItemIconItemTypeImageUrl,
			Src:      SubRouteIconURL(route.Path),
		})
		if err != nil {
			return total, err
		}

		query := global.Db.Model(&models.ItemIcon{}).Where("user_id = ?", userID)
		if route.Mode == SubRouteModePath {
			query = query.Where("(only_name = ? OR url = ?)", route.Path, "/app/"+route.Path+"/")
		} else {
			query = query.Where("only_name = ?", route.Path)
		}

		result := query.Update("icon_json", string(iconJSON))
		if result.Error != nil {
			return total, result.Error
		}
		total += result.RowsAffected
	}
	return total, nil
}
