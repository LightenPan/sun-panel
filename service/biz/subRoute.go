package biz

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"unicode/utf8"

	"github.com/google/uuid"
)

type SubRouteType struct {
}

const (
	SubRouteModePath      = "path"
	SubRouteModeSubdomain = "subdomain"
)

// 响应内容替换规则（类似 nginx sub_filter）
type SubFilter struct {
	From          string `json:"from"`
	To            string `json:"to"`
	CaseSensitive bool   `json:"caseSensitive,omitempty"`
}

// 子路由配置
type SubRouteInfo struct {
	ID                    string      `json:"id"`
	Name                  string      `json:"name"`
	Mode                  string      `json:"mode"` // path | subdomain
	Path                  string      `json:"path"` // 路径模式下的 slug；子域名模式下作为标识
	Host                  string      `json:"host"` // 子域名模式下的完整主机名
	Target                string      `json:"target"`
	StripPrefix           bool        `json:"stripPrefix"` // 仅路径模式生效
	SubFilters            []SubFilter `json:"subFilters"`
	SubFilterTypes        []string    `json:"subFilterTypes"`
	SubFilterOnce         bool        `json:"subFilterOnce"`
	SubFilterLastModified bool        `json:"subFilterLastModified"`
	Enabled               bool        `json:"enabled"`
	Sort                  int         `json:"sort"`
}

var (
	ErrSubRouteNameInvalid      = errors.New("sub-route name is required and cannot exceed 50 characters")
	ErrSubRoutePathInvalid      = errors.New("sub-route path is invalid, it must be 1-32 characters and match ^[a-z0-9][a-z0-9_-]*$")
	ErrSubRoutePathExisted      = errors.New("sub-route path already exists")
	ErrSubRouteTargetInvalid    = errors.New("sub-route target must be an absolute http/https URL without fragment")
	ErrSubRouteModeInvalid      = errors.New("sub-route mode must be path or subdomain")
	ErrSubRouteHostInvalid      = errors.New("sub-route host is invalid")
	ErrSubRouteHostExisted      = errors.New("sub-route host already exists")
	ErrSubRouteSubFilterInvalid = errors.New("sub-route sub_filter rules are invalid")
)

const (
	maxSubFilterRules = 300
	maxSubFilterFrom  = 2000
	maxSubFilterTo    = 4000
	maxSubFilterTypes = 20
)

var (
	// 路径规则：小写字母或数字开头，仅包含小写字母、数字、下划线和中划线
	subRoutePathRegexp = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	// 主机名规则：DNS label，最多 253 字符
	subdomainHostRegexp = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)
)

// 获取子路由列表
func (s *SubRouteType) GetList() ([]SubRouteInfo, error) {
	list := []SubRouteInfo{}
	if err := global.SystemSetting.GetValueByInterface(systemSetting.SUB_ROUTES, &list); err != nil {
		// 未配置时返回空列表
		if errors.Is(err, systemSetting.ErrorNoExists) {
			return list, nil
		}
		return nil, err
	}
	for i := range list {
		if list[i].Mode == "" {
			list[i].Mode = SubRouteModePath
		}
		if list[i].SubFilters == nil {
			list[i].SubFilters = []SubFilter{}
		}
		if list[i].SubFilterTypes == nil {
			list[i].SubFilterTypes = []string{}
		}
	}
	return list, nil
}

// 按路径查找启用的路径模式子路由
func (s *SubRouteType) FindEnabledByPath(path string) (SubRouteInfo, bool) {
	list, err := s.GetList()
	if err != nil {
		return SubRouteInfo{}, false
	}
	for i := range list {
		if list[i].Enabled && list[i].Mode == SubRouteModePath && list[i].Path == path {
			return list[i], true
		}
	}
	return SubRouteInfo{}, false
}

// 按 Host 查找启用的子域名模式子路由
func (s *SubRouteType) FindEnabledSubdomainByHost(host string) (SubRouteInfo, bool) {
	list, err := s.GetList()
	if err != nil {
		return SubRouteInfo{}, false
	}
	for i := range list {
		if list[i].Enabled && list[i].Mode == SubRouteModeSubdomain && strings.EqualFold(list[i].Host, host) {
			return list[i], true
		}
	}
	return SubRouteInfo{}, false
}

// 保存子路由列表（整表覆盖）
func (s *SubRouteType) SaveList(list []SubRouteInfo) error {
	if list == nil {
		list = []SubRouteInfo{}
	}

	seenIds := map[string]bool{}
	seenPaths := map[string]bool{}
	seenHosts := map[string]bool{}

	for i := range list {
		list[i].Name = strings.TrimSpace(list[i].Name)
		if list[i].Name == "" || utf8.RuneCountInString(list[i].Name) > 50 {
			return ErrSubRouteNameInvalid
		}

		list[i].Mode = strings.ToLower(strings.TrimSpace(list[i].Mode))
		if list[i].Mode == "" {
			list[i].Mode = SubRouteModePath
		}
		if list[i].Mode != SubRouteModePath && list[i].Mode != SubRouteModeSubdomain {
			return ErrSubRouteModeInvalid
		}

		list[i].Path = strings.ToLower(strings.TrimSpace(list[i].Path))
		if len(list[i].Path) > 32 || !subRoutePathRegexp.MatchString(list[i].Path) {
			return ErrSubRoutePathInvalid
		}
		if seenPaths[list[i].Path] {
			return ErrSubRoutePathExisted
		}
		seenPaths[list[i].Path] = true

		if list[i].Mode == SubRouteModeSubdomain {
			list[i].Host = strings.ToLower(strings.TrimSpace(list[i].Host))
			if err := validateSubdomainHost(list[i].Host); err != nil {
				return err
			}
			if seenHosts[list[i].Host] {
				return ErrSubRouteHostExisted
			}
			seenHosts[list[i].Host] = true
		} else {
			list[i].Host = ""
		}

		target, err := normalizeSubRouteTarget(list[i].Target)
		if err != nil {
			return err
		}
		list[i].Target = target

		if err := normalizeSubFilters(&list[i]); err != nil {
			return err
		}

		// id 为空或重复时生成新的 UUID
		if list[i].ID == "" || seenIds[list[i].ID] {
			list[i].ID = uuid.NewString()
		}
		seenIds[list[i].ID] = true
	}

	// 按 sort 升序排序后保存
	sort.SliceStable(list, func(i, j int) bool {
		return list[i].Sort < list[j].Sort
	})

	return global.SystemSetting.Set(systemSetting.SUB_ROUTES, list)
}

// 校验并规范化 sub_filter 配置
func normalizeSubFilters(route *SubRouteInfo) error {
	if route.SubFilters == nil {
		route.SubFilters = []SubFilter{}
	}
	if len(route.SubFilters) > maxSubFilterRules {
		return ErrSubRouteSubFilterInvalid
	}
	for i := range route.SubFilters {
		from := route.SubFilters[i].From
		to := route.SubFilters[i].To
		if strings.TrimSpace(from) == "" || utf8.RuneCountInString(from) > maxSubFilterFrom || utf8.RuneCountInString(to) > maxSubFilterTo {
			return ErrSubRouteSubFilterInvalid
		}
	}

	if route.SubFilterTypes == nil {
		route.SubFilterTypes = []string{}
	}
	if len(route.SubFilterTypes) > maxSubFilterTypes {
		return ErrSubRouteSubFilterInvalid
	}
	seenTypes := map[string]bool{}
	types := make([]string, 0, len(route.SubFilterTypes))
	for _, value := range route.SubFilterTypes {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			return ErrSubRouteSubFilterInvalid
		}
		if seenTypes[value] {
			continue
		}
		seenTypes[value] = true
		types = append(types, value)
	}
	route.SubFilterTypes = types

	return nil
}

func validateSubdomainHost(host string) error {
	if host == "" || len(host) > 253 {
		return ErrSubRouteHostInvalid
	}
	if host == "localhost" || net.ParseIP(host) != nil {
		return ErrSubRouteHostInvalid
	}
	if !subdomainHostRegexp.MatchString(host) {
		return ErrSubRouteHostInvalid
	}
	return nil
}

// 校验并规范化子路由目标地址
func normalizeSubRouteTarget(target string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(target))
	if err != nil {
		return "", ErrSubRouteTargetInvalid
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Fragment != "" || u.ForceQuery {
		return "", ErrSubRouteTargetInvalid
	}

	// 只去掉路径末尾的斜杠，保留 query（例如带 token 的完整地址）。
	if u.Path != "/" {
		u.Path = strings.TrimRight(u.Path, "/")
	}
	return u.String(), nil
}
