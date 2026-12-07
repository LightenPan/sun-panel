package biz

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/lib/docker"
	"sun-panel/lib/dockerHub"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
	"github.com/google/uuid"
)

// Docker market labels applied to containers created by the market.
const (
	marketLabelKey     = "sun-panel.market"
	marketRepoLabelKey = "sun-panel.market.repo"
	marketTagLabelKey  = "sun-panel.market.tag"

	marketLabelFilter = marketLabelKey + "=1"

	marketJobTTL            = 2 * time.Hour
	marketJobGCMinInterval  = 10 * time.Minute
	marketJobMessageMaxSize = 500
	marketEnvValueMaxSize   = 4096
	marketRepoMaxSize       = 200
	marketStopTimeout       = 10
)

// Async job statuses.
const (
	MarketJobStatusPending    = "pending"
	MarketJobStatusPulling    = "pulling"
	MarketJobStatusInspecting = "inspecting"
	MarketJobStatusCreating   = "creating"
	MarketJobStatusStarting   = "starting"
	MarketJobStatusDone       = "done"
	MarketJobStatusError      = "error"
)

var (
	marketRepoRegexp          = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/-]*$`)
	marketTagRegexp           = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
	marketContainerNameRegexp = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`)
	marketEnvKeyRegexp        = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

	errMarketRepoInvalid        = errors.New("invalid repository name: it must be 1-200 characters matching ^[a-zA-Z0-9][a-zA-Z0-9._/-]*$ without '..'")
	errMarketTagInvalid         = errors.New("invalid image tag: it must match ^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$")
	errMarketNameInvalid        = errors.New("invalid container name: it must match ^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$")
	errMarketNameExists         = errors.New("container name already exists")
	errMarketNetworkModeInvalid = errors.New("networkMode must be bridge or host")
	errMarketRestartInvalid     = errors.New("restartPolicy must be one of unless-stopped, always, on-failure, no")
	errMarketPortInvalid        = errors.New("invalid port mapping: containerPort must be 1-65535, hostPort must be 0-65535 (0 for automatic allocation) and protocol must be tcp or udp")
	errMarketVolumeInvalid      = errors.New("invalid volume: hostPath and containerPath must be absolute paths without '..' or ':'")
	errMarketEnvInvalid         = errors.New("invalid environment variable: key must match ^[A-Za-z_][A-Za-z0-9_]*$ and value must not exceed 4096 characters")
	errMarketIDRequired         = errors.New("container id is required")
	errMarketNotManaged         = errors.New("container is not managed by the Docker market")
	errMarketJobIDRequired      = errors.New("jobId is required")
	errMarketJobNotFound        = errors.New("job not found or expired")
)

// DockerMarketType implements the Docker application market.
type DockerMarketType struct {
}

// ---------------------------------------------------------------------------
// Jobs
// ---------------------------------------------------------------------------

type marketJob struct {
	ID        string
	Status    string
	Message   string
	Progress  int
	Result    interface{}
	UpdatedAt time.Time
}

var (
	marketJobsMu    sync.Mutex
	marketJobs      = make(map[string]*marketJob)
	lastMarketJobGC = time.Now()
)

func registerMarketJob(jobID string) {
	marketJobsMu.Lock()
	defer marketJobsMu.Unlock()
	maybeGCMarketJobsLocked()
	marketJobs[jobID] = &marketJob{
		ID:        jobID,
		Status:    MarketJobStatusPending,
		Message:   "Task queued",
		Progress:  0,
		UpdatedAt: time.Now(),
	}
}

// updateMarketJob updates a job. A negative progress leaves progress unchanged.
func updateMarketJob(jobID, status, message string, progress int, result interface{}) {
	marketJobsMu.Lock()
	defer marketJobsMu.Unlock()

	job, ok := marketJobs[jobID]
	if !ok {
		return
	}
	if status != "" {
		job.Status = status
	}
	if message != "" {
		job.Message = truncateMarketMessage(message)
	}
	if progress >= 0 {
		job.Progress = progress
	}
	if result != nil {
		job.Result = result
	}
	job.UpdatedAt = time.Now()
	maybeGCMarketJobsLocked()
}

func failMarketJob(jobID string, err error) {
	updateMarketJob(jobID, MarketJobStatusError, err.Error(), -1, nil)
}

func getMarketJob(jobID string) (dockerApiStructs.MarketJobStatusResp, error) {
	marketJobsMu.Lock()
	defer marketJobsMu.Unlock()
	maybeGCMarketJobsLocked()

	job, ok := marketJobs[jobID]
	if !ok {
		return dockerApiStructs.MarketJobStatusResp{}, errMarketJobNotFound
	}
	return dockerApiStructs.MarketJobStatusResp{
		Status:   job.Status,
		Message:  job.Message,
		Progress: job.Progress,
		Result:   job.Result,
	}, nil
}

func maybeGCMarketJobsLocked() {
	now := time.Now()
	if now.Sub(lastMarketJobGC) < marketJobGCMinInterval {
		return
	}
	lastMarketJobGC = now
	for id, job := range marketJobs {
		if now.Sub(job.UpdatedAt) > marketJobTTL {
			delete(marketJobs, id)
		}
	}
}

func truncateMarketMessage(message string) string {
	message = strings.Join(strings.Fields(message), " ")
	if len(message) > marketJobMessageMaxSize {
		return message[:marketJobMessageMaxSize] + "..."
	}
	return message
}

// ---------------------------------------------------------------------------
// Hub queries
// ---------------------------------------------------------------------------

func (m *DockerMarketType) GetCategories() ([]dockerApiStructs.MarketCategory, error) {
	categories, err := dockerHub.GetCategories()
	if err != nil {
		return nil, err
	}
	return toMarketCategories(categories), nil
}

func (m *DockerMarketType) Search(query, category string, page, pageSize int) (dockerApiStructs.MarketSearchResp, error) {
	query = strings.TrimSpace(query)
	category = strings.TrimSpace(category)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 24
	}
	if pageSize > 50 {
		pageSize = 50
	}
	if query == "" && category == "" {
		query = "*"
	}

	var (
		pageData dockerHub.SearchPage
		err      error
	)
	if category != "" {
		pageData, err = dockerHub.SearchByCategory(category, query, page, pageSize)
	} else {
		pageData, err = dockerHub.Search(query, page, pageSize)
	}
	if err != nil {
		return dockerApiStructs.MarketSearchResp{}, err
	}

	resp := dockerApiStructs.MarketSearchResp{
		List:     make([]dockerApiStructs.MarketSearchItem, 0, len(pageData.List)),
		Count:    pageData.Count,
		Page:     page,
		HasMore:  pageData.HasMore,
		Filtered: pageData.Filtered,
	}
	for _, item := range pageData.List {
		resp.List = append(resp.List, dockerApiStructs.MarketSearchItem{
			Repo:        item.Repo,
			Name:        item.Name,
			Description: item.Description,
			Stars:       item.Stars,
			Pulls:       item.Pulls,
			Official:    item.Official,
			Categories:  toMarketCategories(item.Categories),
			LogoURL:     item.LogoURL,
		})
	}
	return resp, nil
}

func (m *DockerMarketType) Detail(repo string) (dockerApiStructs.MarketDetailResp, error) {
	repo = strings.TrimSpace(repo)
	if err := validateMarketRepo(repo); err != nil {
		return dockerApiStructs.MarketDetailResp{}, err
	}

	detail, err := dockerHub.GetRepository(repo)
	if err != nil {
		return dockerApiStructs.MarketDetailResp{}, err
	}
	tags, err := dockerHub.GetTags(repo)
	if err != nil {
		return dockerApiStructs.MarketDetailResp{}, err
	}
	if tags == nil {
		tags = []string{}
	}

	return dockerApiStructs.MarketDetailResp{
		Repo:            repo,
		Description:     detail.Description,
		FullDescription: detail.FullDescription,
		Stars:           detail.StarCount,
		Pulls:           detail.PullCount,
		Official:        strings.EqualFold(detail.Namespace, "library"),
		Categories:      toMarketCategories(detail.Categories),
		LogoURL:         detail.LogoURL,
		Tags:            tags,
	}, nil
}

func toMarketCategories(categories []dockerHub.Category) []dockerApiStructs.MarketCategory {
	list := make([]dockerApiStructs.MarketCategory, 0, len(categories))
	for _, category := range categories {
		list = append(list, dockerApiStructs.MarketCategory{
			Name: category.Name,
			Slug: category.Slug,
		})
	}
	return list
}

// ---------------------------------------------------------------------------
// Prepare / install
// ---------------------------------------------------------------------------

type marketInstallParams struct {
	repo          string
	tag           string
	imageRef      string
	name          string
	networkMode   string
	restartPolicy container.RestartPolicyMode
	portSet       nat.PortSet
	portMap       nat.PortMap
	portsIgnored  bool
	binds         []string
	env           []string
}

func (m *DockerMarketType) Prepare(repo, tag string) (string, error) {
	repo = strings.TrimSpace(repo)
	tag = normalizeMarketTag(tag)
	if err := validateMarketRepo(repo); err != nil {
		return "", err
	}
	if err := validateMarketTag(tag); err != nil {
		return "", err
	}

	jobID := uuid.NewString()
	registerMarketJob(jobID)
	go runMarketPrepareJob(jobID, repo, tag)
	return jobID, nil
}

func runMarketPrepareJob(jobID, repo, tag string) {
	imageRef := repo + ":" + tag

	client, err := docker.NewClient()
	if err != nil {
		failMarketJob(jobID, err)
		return
	}
	defer client.Close()

	ctx := context.Background()
	updateMarketJob(jobID, MarketJobStatusPulling, "Preparing image "+imageRef, 5, nil)

	exists, err := client.CheckImageExist(imageRef)
	if err != nil {
		failMarketJob(jobID, err)
		return
	}
	if !exists {
		if err := pullMarketImage(ctx, client, jobID, imageRef); err != nil {
			failMarketJob(jobID, err)
			return
		}
	} else {
		updateMarketJob(jobID, MarketJobStatusPulling, "Image already exists locally: "+imageRef, 60, nil)
	}

	updateMarketJob(jobID, MarketJobStatusInspecting, "Inspecting image configuration", 85, nil)
	inspect, err := client.InspectImage(ctx, imageRef)
	if err != nil {
		failMarketJob(jobID, err)
		return
	}

	updateMarketJob(jobID, MarketJobStatusDone, "Image is ready", 100, marketImageInfo(imageRef, inspect))
}

func (m *DockerMarketType) Install(req dockerApiStructs.MarketInstallReq) (string, error) {
	repo := strings.TrimSpace(req.Repo)
	tag := normalizeMarketTag(req.Tag)
	if err := validateMarketRepo(repo); err != nil {
		return "", err
	}
	if err := validateMarketTag(tag); err != nil {
		return "", err
	}

	networkMode, err := normalizeMarketNetworkMode(req.NetworkMode)
	if err != nil {
		return "", err
	}
	restartPolicy, err := normalizeMarketRestartPolicy(req.RestartPolicy)
	if err != nil {
		return "", err
	}
	name, err := resolveMarketContainerName(req.Name, repo)
	if err != nil {
		return "", err
	}
	portSet, portMap, portsIgnored, err := buildMarketPorts(req.Ports, networkMode)
	if err != nil {
		return "", err
	}
	binds, err := buildMarketBinds(req.Volumes)
	if err != nil {
		return "", err
	}
	env, err := buildMarketEnv(req.Env)
	if err != nil {
		return "", err
	}

	client, err := docker.NewClient()
	if err != nil {
		return "", err
	}
	defer client.Close()

	exists, err := client.ContainerExists(context.Background(), name)
	if err != nil {
		return "", err
	}
	if exists {
		return "", errMarketNameExists
	}

	jobID := uuid.NewString()
	registerMarketJob(jobID)
	params := marketInstallParams{
		repo:          repo,
		tag:           tag,
		imageRef:      repo + ":" + tag,
		name:          name,
		networkMode:   networkMode,
		restartPolicy: restartPolicy,
		portSet:       portSet,
		portMap:       portMap,
		portsIgnored:  portsIgnored,
		binds:         binds,
		env:           env,
	}
	go runMarketInstallJob(jobID, params)
	return jobID, nil
}

func runMarketInstallJob(jobID string, params marketInstallParams) {
	client, err := docker.NewClient()
	if err != nil {
		failMarketJob(jobID, err)
		return
	}
	defer client.Close()

	ctx := context.Background()

	exists, err := client.CheckImageExist(params.imageRef)
	if err != nil {
		failMarketJob(jobID, err)
		return
	}
	if !exists {
		if err := pullMarketImage(ctx, client, jobID, params.imageRef); err != nil {
			failMarketJob(jobID, err)
			return
		}
	} else {
		updateMarketJob(jobID, MarketJobStatusPulling, "Image already exists locally: "+params.imageRef, 50, nil)
	}

	updateMarketJob(jobID, MarketJobStatusCreating, "Creating container "+params.name, 65, nil)
	config := &container.Config{
		Image:        params.imageRef,
		Env:          params.env,
		ExposedPorts: params.portSet,
		Labels: map[string]string{
			marketLabelKey:     "1",
			marketRepoLabelKey: params.repo,
			marketTagLabelKey:  params.tag,
		},
	}
	hostConfig := &container.HostConfig{
		PortBindings:  params.portMap,
		Binds:         params.binds,
		RestartPolicy: container.RestartPolicy{Name: params.restartPolicy},
		NetworkMode:   container.NetworkMode(params.networkMode),
	}

	created, err := client.CreateContainer(ctx, params.name, config, hostConfig)
	if err != nil {
		failMarketJob(jobID, err)
		return
	}

	updateMarketJob(jobID, MarketJobStatusStarting, "Starting container "+params.name, 85, nil)
	if err := client.StartContainer(ctx, created.ID); err != nil {
		// Do not leave a half-installed container behind.
		_ = client.RemoveContainer(ctx, created.ID, true)
		failMarketJob(jobID, err)
		return
	}

	message := "Container started"
	if params.portsIgnored {
		message = "Container started (host network: port mappings ignored)"
	}
	updateMarketJob(jobID, MarketJobStatusDone, message, 100, dockerApiStructs.MarketInstallResult{
		ContainerID: created.ID,
		Name:        params.name,
	})
}

func pullMarketImage(ctx context.Context, client docker.Client, jobID, imageRef string) error {
	updateMarketJob(jobID, MarketJobStatusPulling, "Pulling image "+imageRef, 10, nil)
	messages := 0
	return client.PullImageWithProgress(ctx, imageRef, func(message string) {
		messages++
		progress := 10 + messages
		if progress > 80 {
			progress = 80
		}
		updateMarketJob(jobID, MarketJobStatusPulling, message, progress, nil)
	})
}

func marketImageInfo(imageRef string, inspect types.ImageInspect) dockerApiStructs.MarketImageInfo {
	info := dockerApiStructs.MarketImageInfo{
		Image:        imageRef,
		ExposedPorts: []string{},
		Volumes:      []string{},
		Env:          []string{},
		Entrypoint:   []string{},
		Cmd:          []string{},
	}
	if inspect.Config == nil {
		return info
	}

	for port := range inspect.Config.ExposedPorts {
		info.ExposedPorts = append(info.ExposedPorts, string(port))
	}
	for volume := range inspect.Config.Volumes {
		info.Volumes = append(info.Volumes, volume)
	}
	info.Env = append(info.Env, inspect.Config.Env...)
	info.Entrypoint = append(info.Entrypoint, inspect.Config.Entrypoint...)
	info.Cmd = append(info.Cmd, inspect.Config.Cmd...)

	sort.Strings(info.ExposedPorts)
	sort.Strings(info.Volumes)
	sort.Strings(info.Env)
	return info
}

func (m *DockerMarketType) JobStatus(jobID string) (dockerApiStructs.MarketJobStatusResp, error) {
	jobID = strings.TrimSpace(jobID)
	if jobID == "" {
		return dockerApiStructs.MarketJobStatusResp{}, errMarketJobIDRequired
	}
	return getMarketJob(jobID)
}

// ---------------------------------------------------------------------------
// Installed containers
// ---------------------------------------------------------------------------

func (m *DockerMarketType) Installed() ([]dockerApiStructs.MarketContainerInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()

	containers, err := client.ListContainersByLabel(context.Background(), marketLabelFilter)
	if err != nil {
		return nil, err
	}

	list := make([]dockerApiStructs.MarketContainerInfo, 0, len(containers))
	for _, item := range containers {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		ports := make([]dockerApiStructs.MarketContainerPort, 0, len(item.Ports))
		for _, port := range item.Ports {
			ports = append(ports, dockerApiStructs.MarketContainerPort{
				IP:          port.IP,
				PublicPort:  port.PublicPort,
				PrivatePort: port.PrivatePort,
				Type:        port.Type,
			})
		}
		list = append(list, dockerApiStructs.MarketContainerInfo{
			ID:      item.ID,
			Name:    name,
			Image:   item.Image,
			State:   item.State,
			Status:  item.Status,
			Created: item.Created,
			Ports:   ports,
		})
	}
	return list, nil
}

func (m *DockerMarketType) StartContainer(id string) error {
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := ensureMarketContainer(client, id); err != nil {
		return err
	}
	return client.StartContainer(context.Background(), id)
}

func (m *DockerMarketType) StopContainer(id string) error {
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := ensureMarketContainer(client, id); err != nil {
		return err
	}
	return client.StopContainer(context.Background(), id, marketStopTimeout)
}

func (m *DockerMarketType) RemoveContainer(id string, force bool) error {
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := ensureMarketContainer(client, id); err != nil {
		return err
	}
	return client.RemoveContainer(context.Background(), id, force)
}

func ensureMarketContainer(client docker.Client, id string) error {
	if strings.TrimSpace(id) == "" {
		return errMarketIDRequired
	}
	info, err := client.InspectContainer(id)
	if err != nil {
		return err
	}
	if info.Config == nil || info.Config.Labels[marketLabelKey] != "1" {
		return errMarketNotManaged
	}
	return nil
}

// ---------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------

func validateMarketRepo(repo string) error {
	if repo == "" || len(repo) > marketRepoMaxSize ||
		!marketRepoRegexp.MatchString(repo) ||
		strings.Contains(repo, "..") ||
		strings.HasPrefix(repo, "/") ||
		strings.HasSuffix(repo, "/") ||
		strings.Contains(repo, "//") {
		return errMarketRepoInvalid
	}
	return nil
}

func normalizeMarketTag(tag string) string {
	if strings.TrimSpace(tag) == "" {
		return "latest"
	}
	return tag
}

func validateMarketTag(tag string) error {
	if !marketTagRegexp.MatchString(tag) {
		return errMarketTagInvalid
	}
	return nil
}

func resolveMarketContainerName(name, repo string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = defaultMarketContainerName(repo)
	}
	if !marketContainerNameRegexp.MatchString(name) {
		return "", errMarketNameInvalid
	}
	return name, nil
}

func defaultMarketContainerName(repo string) string {
	base := repo
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}

	var builder strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
			builder.WriteRune(r)
		default:
			builder.WriteRune('-')
		}
	}

	name := strings.Trim(builder.String(), "._-")
	if len(name) > 63 {
		name = name[:63]
	}
	name = strings.TrimRight(name, "._-")
	if name == "" {
		name = "market-app"
	}
	return name
}

func normalizeMarketNetworkMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "bridge":
		return "bridge", nil
	case "host":
		return "host", nil
	default:
		return "", errMarketNetworkModeInvalid
	}
}

func normalizeMarketRestartPolicy(policy string) (container.RestartPolicyMode, error) {
	switch strings.ToLower(strings.TrimSpace(policy)) {
	case "", "unless-stopped":
		return container.RestartPolicyUnlessStopped, nil
	case "always":
		return container.RestartPolicyAlways, nil
	case "on-failure":
		return container.RestartPolicyOnFailure, nil
	case "no":
		return container.RestartPolicyDisabled, nil
	default:
		return "", errMarketRestartInvalid
	}
}

func buildMarketPorts(ports []dockerApiStructs.MarketPort, networkMode string) (nat.PortSet, nat.PortMap, bool, error) {
	if networkMode == "host" {
		// Docker ignores port mappings in host network mode.
		return nil, nil, true, nil
	}

	portSet := nat.PortSet{}
	portMap := nat.PortMap{}
	for _, item := range ports {
		protocol := strings.ToLower(strings.TrimSpace(item.Protocol))
		if protocol == "" {
			protocol = "tcp"
		}
		if protocol != "tcp" && protocol != "udp" {
			return nil, nil, false, errMarketPortInvalid
		}
		if item.ContainerPort < 1 || item.ContainerPort > 65535 {
			return nil, nil, false, errMarketPortInvalid
		}
		if item.HostPort < 0 || item.HostPort > 65535 {
			return nil, nil, false, errMarketPortInvalid
		}

		port := nat.Port(fmt.Sprintf("%d/%s", item.ContainerPort, protocol))
		if _, exists := portSet[port]; exists {
			return nil, nil, false, fmt.Errorf("duplicate container port: %s", string(port))
		}
		portSet[port] = struct{}{}

		hostPort := ""
		if item.HostPort > 0 {
			hostPort = strconv.Itoa(item.HostPort)
		}
		portMap[port] = append(portMap[port], nat.PortBinding{
			HostIP:   "",
			HostPort: hostPort,
		})
	}
	return portSet, portMap, false, nil
}

func buildMarketBinds(volumes []dockerApiStructs.MarketVolume) ([]string, error) {
	binds := make([]string, 0, len(volumes))
	seenContainerPaths := make(map[string]bool, len(volumes))

	for _, volume := range volumes {
		hostPath := strings.TrimSpace(volume.HostPath)
		containerPath := strings.TrimSpace(volume.ContainerPath)
		if hostPath == "" || containerPath == "" ||
			!path.IsAbs(hostPath) || !path.IsAbs(containerPath) ||
			hasDotDotSegment(hostPath) || hasDotDotSegment(containerPath) ||
			strings.Contains(hostPath, ":") || strings.Contains(containerPath, ":") ||
			strings.ContainsRune(hostPath, '\x00') || strings.ContainsRune(containerPath, '\x00') {
			return nil, errMarketVolumeInvalid
		}
		if seenContainerPaths[containerPath] {
			return nil, fmt.Errorf("duplicate volume container path: %s", containerPath)
		}
		seenContainerPaths[containerPath] = true

		bind := hostPath + ":" + containerPath
		if volume.ReadOnly {
			bind += ":ro"
		}
		binds = append(binds, bind)
	}
	return binds, nil
}

func buildMarketEnv(env []dockerApiStructs.MarketEnv) ([]string, error) {
	result := make([]string, 0, len(env))
	for _, item := range env {
		if !marketEnvKeyRegexp.MatchString(item.Key) || len(item.Value) > marketEnvValueMaxSize {
			return nil, errMarketEnvInvalid
		}
		result = append(result, item.Key+"="+item.Value)
	}
	return result, nil
}

func hasDotDotSegment(p string) bool {
	for _, segment := range strings.Split(p, "/") {
		if segment == ".." {
			return true
		}
	}
	return false
}
