// Package dockerHub provides a small public Docker Hub API client used by the
// Docker application market. All responses are cached in memory to avoid
// hammering the public Hub API.
package dockerHub

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	apiBaseURL = "https://hub.docker.com/v2"

	userAgent      = "Sun-Panel"
	requestTimeout = 15 * time.Second

	categoriesCacheTTL = 10 * time.Minute
	searchCacheTTL     = 5 * time.Minute
	repositoryCacheTTL = 10 * time.Minute
	tagsCacheTTL       = 10 * time.Minute

	// Max number of repository detail lookups performed for a single category
	// filtered search page.
	categoryDetailLimit = 24
	// Max concurrent repository detail requests.
	detailConcurrency = 5

	maxErrorSnippet = 300
)

// Category is a Docker Hub category.
type Category struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// SearchItem is one entry of the Hub search response.
type SearchItem struct {
	RepoName         string `json:"repo_name"`
	ShortDescription string `json:"short_description"`
	StarCount        int64  `json:"star_count"`
	PullCount        int64  `json:"pull_count"`
	RepoOwner        string `json:"repo_owner"`
	IsAutomated      bool   `json:"is_automated"`
	IsOfficial       bool   `json:"is_official"`
}

// SearchResponse is the Hub search response.
type SearchResponse struct {
	Count   int64        `json:"count"`
	Next    string       `json:"next"`
	Results []SearchItem `json:"results"`
}

// Repository is a subset of the Hub repository detail response.
type Repository struct {
	Name            string     `json:"name"`
	Namespace       string     `json:"namespace"`
	User            string     `json:"user"`
	Description     string     `json:"description"`
	FullDescription string     `json:"full_description"`
	StarCount       int64      `json:"star_count"`
	PullCount       int64      `json:"pull_count"`
	Categories      []Category `json:"categories"`
	LogoURL         string     `json:"logo_url"`
}

// RepositoryInfo is a normalized repository entry used by the market.
type RepositoryInfo struct {
	Repo            string
	Name            string
	Description     string
	FullDescription string
	Stars           int64
	Pulls           int64
	Official        bool
	Categories      []Category
	LogoURL         string
}

// SearchPage is a normalized page of search results.
type SearchPage struct {
	List     []RepositoryInfo
	Count    int64
	HasMore  bool
	Filtered bool
}

// ---------------------------------------------------------------------------
// TTL cache
// ---------------------------------------------------------------------------

type cacheEntry[T any] struct {
	value  T
	expire time.Time
}

type ttlCache[T any] struct {
	mu        sync.Mutex
	items     map[string]cacheEntry[T]
	lastSweep time.Time
}

func newTTLCache[T any]() *ttlCache[T] {
	return &ttlCache[T]{
		items:     make(map[string]cacheEntry[T]),
		lastSweep: time.Now(),
	}
}

func (c *ttlCache[T]) get(key string) (T, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.items[key]
	if !ok {
		var zero T
		return zero, false
	}
	if time.Now().After(entry.expire) {
		delete(c.items, key)
		var zero T
		return zero, false
	}
	return entry.value, true
}

func (c *ttlCache[T]) set(key string, value T, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if now.Sub(c.lastSweep) > 10*time.Minute {
		for k, entry := range c.items {
			if now.After(entry.expire) {
				delete(c.items, k)
			}
		}
		c.lastSweep = now
	}
	c.items[key] = cacheEntry[T]{value: value, expire: now.Add(ttl)}
}

var (
	categoriesCache = newTTLCache[[]Category]()
	searchCache     = newTTLCache[SearchResponse]()
	repositoryCache = newTTLCache[Repository]()
	tagsCache       = newTTLCache[[]string]()

	detailSemaphore = make(chan struct{}, detailConcurrency)

	httpClient = &http.Client{Timeout: requestTimeout}

	markdownImagePattern = regexp.MustCompile(`!\[([^\]]*)\]\((https?://[^)\s]+)`)
	htmlImagePattern     = regexp.MustCompile(`(?i)<img[^>]+src=["'](https?://[^"']+)["']`)
)

// ---------------------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------------------

func getJSON(path string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, apiBaseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("docker hub request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("docker hub returned status %d: %s", resp.StatusCode, errorSnippet(snippet))
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("docker hub response decode failed: %w", err)
	}
	return nil
}

func errorSnippet(body []byte) string {
	snippet := strings.Join(strings.Fields(string(body)), " ")
	if len(snippet) > maxErrorSnippet {
		snippet = snippet[:maxErrorSnippet] + "..."
	}
	if snippet == "" {
		snippet = "(empty response)"
	}
	return snippet
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// NormalizeRepo returns the fully qualified Hub repository name. Official
// images (no namespace) live under library/.
func NormalizeRepo(repo string) string {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ""
	}
	if !strings.Contains(repo, "/") {
		return "library/" + repo
	}
	return repo
}

func escapeRepoPath(fullRepo string) string {
	parts := strings.Split(fullRepo, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func lastRepoComponent(repo string) string {
	if i := strings.LastIndex(repo, "/"); i >= 0 {
		return repo[i+1:]
	}
	return repo
}

func isOfficialNamespace(namespace string) bool {
	return strings.EqualFold(namespace, "library")
}

func hasCategory(categories []Category, slug string) bool {
	for _, category := range categories {
		if category.Slug == slug {
			return true
		}
	}
	return false
}

func cloneCategories(categories []Category) []Category {
	if len(categories) == 0 {
		return []Category{}
	}
	cloned := make([]Category, len(categories))
	copy(cloned, categories)
	return cloned
}

func hasMore(count int64, page, pageSize int) bool {
	if page <= 0 || pageSize <= 0 {
		return false
	}
	return int64(page*pageSize) < count
}

func searchItemToInfo(item SearchItem) RepositoryInfo {
	return RepositoryInfo{
		Repo:        item.RepoName,
		Name:        lastRepoComponent(item.RepoName),
		Description: item.ShortDescription,
		Stars:       item.StarCount,
		Pulls:       item.PullCount,
		Official:    item.IsOfficial,
		Categories:  []Category{},
	}
}

func extractLogoURL(description string) string {
	type imageCandidate struct {
		alt string
		url string
	}

	candidates := make([]imageCandidate, 0)
	for _, match := range markdownImagePattern.FindAllStringSubmatch(description, -1) {
		candidates = append(candidates, imageCandidate{alt: match[1], url: match[2]})
	}
	for _, match := range htmlImagePattern.FindAllStringSubmatch(description, -1) {
		candidates = append(candidates, imageCandidate{url: match[1]})
	}
	if len(candidates) == 0 {
		return ""
	}

	for _, candidate := range candidates {
		alt := strings.ToLower(candidate.alt)
		imageURL := strings.ToLower(candidate.url)
		if strings.Contains(alt, "logo") || strings.Contains(imageURL, "logo") {
			return candidate.url
		}
	}

	for _, candidate := range candidates {
		imageURL := strings.ToLower(candidate.url)
		if strings.Contains(imageURL, "shields.io") ||
			strings.Contains(imageURL, "badge") ||
			strings.Contains(imageURL, "badgen.net") {
			continue
		}
		return candidate.url
	}
	return ""
}

func repositoryToInfo(repo string, detail Repository, fallback *SearchItem) RepositoryInfo {
	info := RepositoryInfo{
		Repo:            repo,
		Name:            detail.Name,
		Description:     detail.Description,
		FullDescription: detail.FullDescription,
		Stars:           detail.StarCount,
		Pulls:           detail.PullCount,
		Official:        isOfficialNamespace(detail.Namespace),
		Categories:      cloneCategories(detail.Categories),
		LogoURL:         detail.LogoURL,
	}
	if info.Name == "" {
		info.Name = lastRepoComponent(repo)
	}
	if fallback != nil {
		if info.Description == "" {
			info.Description = fallback.ShortDescription
		}
		info.Official = info.Official || fallback.IsOfficial
	}
	return info
}

func enrichRepositoryInfos(list []RepositoryInfo) []RepositoryInfo {
	if len(list) == 0 {
		return list
	}

	limit := len(list)
	if limit > categoryDetailLimit {
		limit = categoryDetailLimit
	}
	details := make([]*Repository, limit)

	var wg sync.WaitGroup
	for i := 0; i < limit; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			detailSemaphore <- struct{}{}
			defer func() { <-detailSemaphore }()

			detail, err := GetRepository(list[index].Repo)
			if err == nil {
				details[index] = &detail
			}
		}(i)
	}
	wg.Wait()

	enriched := make([]RepositoryInfo, len(list))
	copy(enriched, list)
	for i := 0; i < limit; i++ {
		if details[i] == nil {
			continue
		}
		fallback := SearchItem{
			RepoName:         list[i].Repo,
			ShortDescription: list[i].Description,
			StarCount:        list[i].Stars,
			PullCount:        list[i].Pulls,
			IsOfficial:       list[i].Official,
		}
		info := repositoryToInfo(list[i].Repo, *details[i], &fallback)
		if info.LogoURL == "" {
			info.LogoURL = list[i].LogoURL
		}
		if len(info.Categories) == 0 {
			info.Categories = cloneCategories(list[i].Categories)
		}
		enriched[i] = info
	}
	return enriched
}

// ---------------------------------------------------------------------------
// Public API
// ---------------------------------------------------------------------------

// GetCategories returns the public Docker Hub categories.
func GetCategories() ([]Category, error) {
	if categories, ok := categoriesCache.get("all"); ok {
		return categories, nil
	}

	// The public endpoint currently returns a bare array. Support the
	// paginated {"results": [...]} shape as well for forward compatibility.
	var raw json.RawMessage
	if err := getJSON("/categories/", &raw); err != nil {
		return nil, err
	}

	var categories []Category
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal(raw, &categories); err != nil {
			return nil, fmt.Errorf("docker hub categories decode failed: %w", err)
		}
	} else {
		var paginated struct {
			Results []Category `json:"results"`
		}
		if err := json.Unmarshal(raw, &paginated); err != nil {
			return nil, fmt.Errorf("docker hub categories decode failed: %w", err)
		}
		categories = paginated.Results
	}

	if categories == nil {
		categories = []Category{}
	}
	categoriesCache.set("all", categories, categoriesCacheTTL)
	return categories, nil
}

// Search queries the Hub repository search endpoint.
func Search(query string, page, pageSize int) (SearchPage, error) {
	key := fmt.Sprintf("%s|%d|%d", query, page, pageSize)
	resp, ok := searchCache.get(key)
	if !ok {
		path := fmt.Sprintf("/search/repositories/?query=%s&page=%d&page_size=%d",
			url.QueryEscape(query), page, pageSize)
		if err := getJSON(path, &resp); err != nil {
			return SearchPage{}, err
		}
		searchCache.set(key, resp, searchCacheTTL)
	}

	list := make([]RepositoryInfo, 0, len(resp.Results))
	for _, item := range resp.Results {
		list = append(list, searchItemToInfo(item))
	}

	return SearchPage{
		List:     list,
		Count:    resp.Count,
		HasMore:  hasMore(resp.Count, page, pageSize),
		Filtered: false,
	}, nil
}

// SearchByCategory searches the Hub and keeps only repositories whose detail
// categories contain the given category slug. Hub search does not support
// category filtering, so details are fetched for up to 24 results. When
// nothing matches, the unfiltered search results are returned with
// Filtered=false.
func SearchByCategory(categorySlug, query string, page, pageSize int) (SearchPage, error) {
	categories, err := GetCategories()
	if err != nil {
		return SearchPage{}, err
	}

	categoryName := ""
	for _, category := range categories {
		if category.Slug == categorySlug {
			categoryName = category.Name
			break
		}
	}
	if categoryName == "" {
		return SearchPage{}, fmt.Errorf("unknown docker hub category: %s", categorySlug)
	}

	searchQuery := query
	if strings.TrimSpace(searchQuery) == "" {
		searchQuery = categoryName
	}

	resp, err := Search(searchQuery, page, pageSize)
	if err != nil {
		return SearchPage{}, err
	}

	enriched := enrichRepositoryInfos(resp.List)
	matched := make([]RepositoryInfo, 0, len(enriched))
	for _, item := range enriched {
		if !hasCategory(item.Categories, categorySlug) {
			continue
		}
		matched = append(matched, item)
	}

	if len(matched) == 0 {
		// Fallback: return the original search page so the market still shows
		// useful results for the category query.
		return SearchPage{
			List:     resp.List,
			Count:    resp.Count,
			HasMore:  resp.HasMore,
			Filtered: false,
		}, nil
	}

	return SearchPage{
		List:     matched,
		Count:    resp.Count,
		HasMore:  resp.HasMore,
		Filtered: true,
	}, nil
}

// GetRepository fetches the detail of a repository. Official images (without a
// namespace) are looked up under library/.
func GetRepository(repo string) (Repository, error) {
	fullRepo := NormalizeRepo(repo)
	if fullRepo == "" {
		return Repository{}, fmt.Errorf("repository is required")
	}
	if cached, ok := repositoryCache.get(fullRepo); ok {
		return cached, nil
	}

	var detail Repository
	path := "/repositories/" + escapeRepoPath(fullRepo) + "/"
	if err := getJSON(path, &detail); err != nil {
		return Repository{}, err
	}
	if detail.Name == "" {
		detail.Name = lastRepoComponent(fullRepo)
	}
	if detail.Namespace == "" {
		detail.Namespace = strings.TrimSuffix(fullRepo, "/"+detail.Name)
	}
	if detail.Categories == nil {
		detail.Categories = []Category{}
	}
	if detail.LogoURL == "" {
		detail.LogoURL = extractLogoURL(detail.FullDescription)
	}

	repositoryCache.set(fullRepo, detail, repositoryCacheTTL)
	return detail, nil
}

// GetTags returns up to 50 tags of a repository. latest is guaranteed to be
// included (first) when the repository has a latest tag.
func GetTags(repo string) ([]string, error) {
	fullRepo := NormalizeRepo(repo)
	if fullRepo == "" {
		return nil, fmt.Errorf("repository is required")
	}
	if cached, ok := tagsCache.get(fullRepo); ok {
		return cached, nil
	}

	var resp struct {
		Results []struct {
			Name string `json:"name"`
		} `json:"results"`
	}
	path := "/repositories/" + escapeRepoPath(fullRepo) + "/tags/?page_size=50"
	if err := getJSON(path, &resp); err != nil {
		return nil, err
	}

	tags := make([]string, 0, len(resp.Results)+1)
	seen := make(map[string]bool, len(resp.Results)+1)
	addTag := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		tags = append(tags, name)
	}

	latestFound := false
	for _, tag := range resp.Results {
		if tag.Name == "latest" {
			latestFound = true
		}
		addTag(tag.Name)
	}

	if !latestFound {
		var latestResp struct {
			Count   int64 `json:"count"`
			Results []struct {
				Name string `json:"name"`
			} `json:"results"`
		}
		latestPath := "/repositories/" + escapeRepoPath(fullRepo) + "/tags/?page_size=1&name=latest"
		if err := getJSON(latestPath, &latestResp); err == nil && latestResp.Count > 0 {
			tags = append([]string{"latest"}, tags...)
		}
	} else if len(tags) > 1 && tags[0] != "latest" {
		// Move latest to the front while keeping the remaining Hub order.
		for i, tag := range tags {
			if tag == "latest" {
				copy(tags[1:i+1], tags[0:i])
				tags[0] = "latest"
				break
			}
		}
	}

	tagsCache.set(fullRepo, tags, tagsCacheTTL)
	return tags, nil
}
