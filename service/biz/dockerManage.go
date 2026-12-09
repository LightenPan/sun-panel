package biz

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/lib/docker"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/registry"
)

type DockerManageType struct {
}

var (
	manageRegistryAuthMu sync.RWMutex
	manageRegistryAuth   = map[string]registry.AuthConfig{}
)

func (m *DockerManageType) ListContainers() ([]dockerApiStructs.ContainerInfoResp, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()

	list, err := client.ListAllContainers()
	if err != nil {
		return nil, err
	}

	resp := make([]dockerApiStructs.ContainerInfoResp, 0, len(list))
	for _, item := range list {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		health := ""
		restartCount := 0
		if inspect, inspectErr := client.InspectContainer(item.ID); inspectErr == nil {
			restartCount = inspect.RestartCount
			if inspect.State != nil && inspect.State.Health != nil {
				health = inspect.State.Health.Status
			}
		}
		resp = append(resp, dockerApiStructs.ContainerInfoResp{
			ContainerInfo: dockerApiStructs.ContainerInfo{
				ID:             item.ID,
				Name:           name,
				Image:          item.Image,
				ImageID:        item.ImageID,
				Command:        item.Command,
				NetworkMode:    item.HostConfig.NetworkMode,
				State:          item.State,
				Status:         item.Status,
				CreateTime:     time.Unix(item.Created, 0).Format(time.DateTime),
				Ports:          containerPorts(item.Ports),
				ComposeProject: item.Labels[composeProjectLabel],
				ComposeService: item.Labels[composeServiceLabel],
				Health:         health,
				RestartCount:   restartCount,
				Labels:         item.Labels,
			},
		})
	}
	return resp, nil
}

const (
	composeProjectLabel      = "com.docker.compose.project"
	composeServiceLabel      = "com.docker.compose.service"
	composeWorkingDirLabel   = "com.docker.compose.project.working_dir"
	composeConfigFilesLabel  = "com.docker.compose.project.config_files"
	dockerStopTimeoutSeconds = 10
)

func containerPorts(ports []types.Port) []dockerApiStructs.ContainerPort {
	resp := make([]dockerApiStructs.ContainerPort, 0, len(ports))
	for _, item := range ports {
		resp = append(resp, dockerApiStructs.ContainerPort{
			IP:          item.IP,
			PrivatePort: item.PrivatePort,
			PublicPort:  item.PublicPort,
			Type:        dockerApiStructs.PostType(item.Type),
		})
	}
	return resp
}

func (m *DockerManageType) GetContainerDetail(id string) (dockerApiStructs.ContainerDetail, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return dockerApiStructs.ContainerDetail{}, errors.New("container id is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ContainerDetail{}, err
	}
	defer client.Close()

	info, err := client.InspectContainer(id)
	if err != nil {
		return dockerApiStructs.ContainerDetail{}, err
	}

	detail := dockerApiStructs.ContainerDetail{
		ID:           info.ID,
		Name:         strings.TrimPrefix(info.Name, "/"),
		Image:        info.Image,
		RestartCount: info.RestartCount,
		Created:      info.Created,
		Ports:        []dockerApiStructs.ContainerPort{},
		Networks:     []dockerApiStructs.ContainerNetwork{},
		Mounts:       []dockerApiStructs.ContainerMount{},
		Env:          []string{},
		Labels:       map[string]string{},
	}
	if info.Config != nil {
		detail.Image = info.Config.Image
		detail.Command = strings.Join(append(append([]string{}, info.Config.Entrypoint...), info.Config.Cmd...), " ")
		detail.Env = append(detail.Env, info.Config.Env...)
		detail.Labels = info.Config.Labels
	}
	if info.State != nil {
		detail.State = info.State.Status
		detail.Status = info.State.Status
		if info.State.Health != nil {
			detail.Health = info.State.Health.Status
		}
	}
	if info.HostConfig != nil {
		detail.NetworkMode = string(info.HostConfig.NetworkMode)
		detail.RestartPolicy = string(info.HostConfig.RestartPolicy.Name)
	}
	if info.NetworkSettings != nil {
		for key, portBindings := range info.NetworkSettings.Ports {
			for _, binding := range portBindings {
				detail.Ports = append(detail.Ports, dockerApiStructs.ContainerPort{
					IP:          binding.HostIP,
					PrivatePort: uint16(key.Int()),
					PublicPort:  parsePort(binding.HostPort),
					Type:        dockerApiStructs.PostType(key.Proto()),
				})
			}
		}
		for name, endpoint := range info.NetworkSettings.Networks {
			if endpoint == nil {
				continue
			}
			detail.Networks = append(detail.Networks, dockerApiStructs.ContainerNetwork{
				Name:      name,
				IPAddress: endpoint.IPAddress,
				Gateway:   endpoint.Gateway,
			})
		}
	}
	for _, mount := range info.Mounts {
		detail.Mounts = append(detail.Mounts, dockerApiStructs.ContainerMount{
			Type:        string(mount.Type),
			Source:      mount.Source,
			Destination: mount.Destination,
			ReadOnly:    !mount.RW,
		})
	}
	sort.Slice(detail.Ports, func(i, j int) bool {
		return detail.Ports[i].PrivatePort < detail.Ports[j].PrivatePort
	})
	sort.Slice(detail.Networks, func(i, j int) bool {
		return detail.Networks[i].Name < detail.Networks[j].Name
	})
	sort.Slice(detail.Mounts, func(i, j int) bool {
		return detail.Mounts[i].Destination < detail.Mounts[j].Destination
	})
	return detail, nil
}

func parsePort(port string) uint16 {
	var result uint16
	_, _ = fmt.Sscanf(port, "%d", &result)
	return result
}

func (m *DockerManageType) ContainerAction(req dockerApiStructs.ContainerActionReq) (dockerApiStructs.ContainerActionResp, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "start", "stop", "restart", "pause", "unpause", "kill", "remove":
	default:
		return dockerApiStructs.ContainerActionResp{}, errors.New("unsupported container action")
	}
	if len(req.IDs) == 0 {
		return dockerApiStructs.ContainerActionResp{}, errors.New("container ids are required")
	}

	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ContainerActionResp{}, err
	}
	defer client.Close()

	results := make([]dockerApiStructs.ContainerActionResult, 0, len(req.IDs))
	for _, rawID := range req.IDs {
		id := strings.TrimSpace(rawID)
		result := dockerApiStructs.ContainerActionResult{ID: id}
		if id == "" {
			result.Error = "container id is required"
			results = append(results, result)
			continue
		}
		err := runContainerAction(context.Background(), client, id, action, req.Force, req.RemoveVolumes)
		result.Success = err == nil
		if err != nil {
			result.Error = err.Error()
		}
		results = append(results, result)
	}
	return dockerApiStructs.ContainerActionResp{Results: results}, nil
}

func runContainerAction(ctx context.Context, client docker.Client, id, action string, force, removeVolumes bool) error {
	switch action {
	case "start":
		return client.StartContainer(ctx, id)
	case "stop":
		return client.StopContainer(ctx, id, dockerStopTimeoutSeconds)
	case "restart":
		return client.RestartContainer(ctx, id, dockerStopTimeoutSeconds)
	case "pause":
		return client.PauseContainer(ctx, id)
	case "unpause":
		return client.UnpauseContainer(ctx, id)
	case "kill":
		return client.KillContainer(ctx, id, "")
	case "remove":
		return client.RemoveContainerWithOptions(ctx, id, force, removeVolumes)
	default:
		return errors.New("unsupported container action")
	}
}

func (m *DockerManageType) RenameContainer(id, name string) error {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if id == "" {
		return errors.New("container id is required")
	}
	if !marketContainerNameRegexp.MatchString(name) {
		return errMarketNameInvalid
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.RenameContainer(context.Background(), id, name)
}

func (m *DockerManageType) ContainerLogs(req dockerApiStructs.ContainerLogsReq) (dockerApiStructs.ContainerLogsResp, error) {
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ContainerLogsResp{}, err
	}
	defer client.Close()

	lines, nextSince, err := client.ContainerLogs(context.Background(), strings.TrimSpace(req.ID), req.Tail, req.Since, req.Timestamps)
	if err != nil {
		return dockerApiStructs.ContainerLogsResp{}, err
	}
	return dockerApiStructs.ContainerLogsResp{Lines: lines, NextSince: nextSince}, nil
}

func (m *DockerManageType) CreateContainer(req dockerApiStructs.ContainerCreateReq) (dockerApiStructs.ContainerCreateResp, error) {
	image := strings.TrimSpace(req.Image)
	if image == "" {
		return dockerApiStructs.ContainerCreateResp{}, errors.New("image is required")
	}
	name, err := resolveMarketContainerName(req.Name, image)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	networkMode, err := normalizeMarketNetworkMode(req.NetworkMode)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	restartPolicy, err := normalizeMarketRestartPolicy(req.RestartPolicy)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	portSet, portMap, _, err := buildMarketPorts(req.Ports, networkMode)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	binds, err := buildMarketBinds(req.Volumes)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	env, err := buildMarketEnv(req.Env)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}

	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	defer client.Close()
	ctx := context.Background()
	exists, err := client.ContainerExists(ctx, name)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	if exists {
		return dockerApiStructs.ContainerCreateResp{}, errMarketNameExists
	}
	if err := ensureImage(ctx, client, image, false); err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}

	created, err := client.CreateContainer(ctx, name, &container.Config{
		Image:        image,
		Env:          env,
		ExposedPorts: portSet,
	}, &container.HostConfig{
		PortBindings:  portMap,
		Binds:         binds,
		RestartPolicy: container.RestartPolicy{Name: restartPolicy},
		NetworkMode:   container.NetworkMode(networkMode),
	})
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	if err := client.StartContainer(ctx, created.ID); err != nil {
		_ = client.RemoveContainer(ctx, created.ID, true)
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	return dockerApiStructs.ContainerCreateResp{ID: created.ID}, nil
}

func (m *DockerManageType) RecreateContainer(id string, pullImage bool) (dockerApiStructs.ContainerCreateResp, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return dockerApiStructs.ContainerCreateResp{}, errors.New("container id is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	defer client.Close()
	ctx := context.Background()

	old, err := client.InspectContainer(id)
	if err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	if old.Config == nil || old.HostConfig == nil {
		return dockerApiStructs.ContainerCreateResp{}, errors.New("container config is unavailable")
	}
	name := strings.TrimPrefix(old.Name, "/")
	if pullImage {
		if err := ensureImage(ctx, client, old.Config.Image, true); err != nil {
			return dockerApiStructs.ContainerCreateResp{}, err
		}
	}
	if old.State != nil && old.State.Running {
		if err := client.StopContainer(ctx, id, dockerStopTimeoutSeconds); err != nil {
			return dockerApiStructs.ContainerCreateResp{}, err
		}
	}
	backupName := fmt.Sprintf("%s-backup-%d", name, time.Now().Unix())
	if err := client.RenameContainer(ctx, id, backupName); err != nil {
		return dockerApiStructs.ContainerCreateResp{}, err
	}

	created, createErr := client.CreateContainer(ctx, name, old.Config, old.HostConfig)
	if createErr != nil {
		_ = client.RenameContainer(ctx, id, name)
		return dockerApiStructs.ContainerCreateResp{}, createErr
	}
	if err := client.StartContainer(ctx, created.ID); err != nil {
		_ = client.RemoveContainer(ctx, created.ID, true)
		_ = client.RenameContainer(ctx, id, name)
		return dockerApiStructs.ContainerCreateResp{}, err
	}
	if err := client.RemoveContainerWithOptions(ctx, id, false, false); err != nil {
		// Keep the new container running; the backup can be removed manually.
	}
	return dockerApiStructs.ContainerCreateResp{ID: created.ID}, nil
}

func ensureImage(ctx context.Context, client docker.Client, image string, forcePull bool) error {
	if !forcePull {
		exists, err := client.CheckImageExist(image)
		if err != nil {
			return err
		}
		if exists {
			return nil
		}
	}
	auth := encodeRegistryAuthForImage(image)
	return client.PullImageWithProgressAuth(ctx, image, auth, nil)
}

func (m *DockerManageType) ListImages() ([]dockerApiStructs.ImageInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	list, err := client.ListImages(context.Background())
	if err != nil {
		return nil, err
	}
	resp := make([]dockerApiStructs.ImageInfo, 0, len(list))
	for _, item := range list {
		resp = append(resp, dockerApiStructs.ImageInfo{
			ID:          item.ID,
			RepoTags:    item.RepoTags,
			RepoDigests: item.RepoDigests,
			Size:        item.Size,
			Created:     item.Created,
			Containers:  item.Containers,
		})
	}
	return resp, nil
}

func (m *DockerManageType) PullImage(reference string) error {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return errors.New("image reference is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return ensureImage(context.Background(), client, reference, true)
}

func (m *DockerManageType) RemoveImage(id string, force bool) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("image id is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	_, err = client.RemoveImage(context.Background(), id, force)
	return err
}

func (m *DockerManageType) PruneImages(danglingOnly bool) (types.ImagesPruneReport, error) {
	client, err := docker.NewClient()
	if err != nil {
		return types.ImagesPruneReport{}, err
	}
	defer client.Close()
	return client.PruneImages(context.Background(), danglingOnly)
}

func (m *DockerManageType) TagImage(source, target string) error {
	source = strings.TrimSpace(source)
	target = strings.TrimSpace(target)
	if source == "" || target == "" {
		return errors.New("source and target are required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.TagImage(context.Background(), source, target)
}

func (m *DockerManageType) CheckImageUpdate(reference string) (dockerApiStructs.ImageCheckUpdateResp, error) {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return dockerApiStructs.ImageCheckUpdateResp{}, errors.New("image reference is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ImageCheckUpdateResp{}, err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	currentDigest := ""
	if inspect, inspectErr := client.InspectImage(ctx, reference); inspectErr == nil {
		for _, digest := range inspect.RepoDigests {
			if idx := strings.Index(digest, "@"); idx >= 0 {
				currentDigest = digest[idx+1:]
				break
			}
		}
	}
	remote, err := client.DistributionInspect(ctx, reference, encodeRegistryAuthForImage(reference))
	if err != nil {
		return dockerApiStructs.ImageCheckUpdateResp{}, err
	}
	remoteDigest := remote.Descriptor.Digest.String()
	return dockerApiStructs.ImageCheckUpdateResp{
		CurrentDigest:   currentDigest,
		RemoteDigest:    remoteDigest,
		UpdateAvailable: currentDigest != "" && remoteDigest != currentDigest,
	}, nil
}

func (m *DockerManageType) RegistryLogin(server, username, password string) (registry.AuthenticateOKBody, error) {
	server = strings.TrimSpace(server)
	username = strings.TrimSpace(username)
	if server == "" {
		server = "https://index.docker.io/v1/"
	}
	auth := registry.AuthConfig{
		ServerAddress: server,
		Username:      username,
		Password:      password,
	}
	client, err := docker.NewClient()
	if err != nil {
		return registry.AuthenticateOKBody{}, err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp, err := client.RegistryLogin(ctx, auth)
	if err != nil {
		return registry.AuthenticateOKBody{}, err
	}
	manageRegistryAuthMu.Lock()
	manageRegistryAuth[normalizeRegistryServer(server)] = auth
	manageRegistryAuthMu.Unlock()
	return resp, nil
}

func normalizeRegistryServer(server string) string {
	server = strings.TrimSpace(strings.ToLower(server))
	server = strings.TrimPrefix(server, "https://")
	server = strings.TrimPrefix(server, "http://")
	server = strings.TrimSuffix(server, "/")
	if server == "" || server == "index.docker.io/v1" || server == "docker.io" {
		return "docker.io"
	}
	return server
}

func registryServerForImage(reference string) string {
	reference = strings.TrimSpace(reference)
	first := reference
	if idx := strings.Index(first, "/"); idx >= 0 {
		first = first[:idx]
	} else {
		return "docker.io"
	}
	if strings.Contains(first, ".") || strings.Contains(first, ":") || first == "localhost" {
		return normalizeRegistryServer(first)
	}
	return "docker.io"
}

func encodeRegistryAuthForImage(reference string) string {
	server := registryServerForImage(reference)
	manageRegistryAuthMu.RLock()
	auth, ok := manageRegistryAuth[server]
	manageRegistryAuthMu.RUnlock()
	if !ok {
		auth = registry.AuthConfig{ServerAddress: server}
	}
	encoded, err := registry.EncodeAuthConfig(auth)
	if err != nil {
		return ""
	}
	return encoded
}

func (m *DockerManageType) ListNetworks() ([]dockerApiStructs.NetworkInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	list, err := client.ListNetworks(context.Background())
	if err != nil {
		return nil, err
	}
	resp := make([]dockerApiStructs.NetworkInfo, 0, len(list))
	for _, item := range list {
		subnet, gateway := "", ""
		if len(item.IPAM.Config) > 0 {
			subnet = item.IPAM.Config[0].Subnet
			gateway = item.IPAM.Config[0].Gateway
		}
		containers := make(map[string]string, len(item.Containers))
		for id, endpoint := range item.Containers {
			containers[id] = endpoint.Name
		}
		ipam := make([]dockerApiStructs.NetworkIPAM, 0, len(item.IPAM.Config))
		for _, config := range item.IPAM.Config {
			ipam = append(ipam, dockerApiStructs.NetworkIPAM{
				Subnet:  config.Subnet,
				Gateway: config.Gateway,
			})
		}
		resp = append(resp, dockerApiStructs.NetworkInfo{
			ID:         item.ID,
			Name:       item.Name,
			Driver:     item.Driver,
			Scope:      item.Scope,
			Internal:   item.Internal,
			Subnet:     subnet,
			Gateway:    gateway,
			IPAM:       ipam,
			Containers: containers,
		})
	}
	return resp, nil
}

func (m *DockerManageType) CreateNetwork(req dockerApiStructs.NetworkCreateReq) (string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", errors.New("network name is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return "", err
	}
	defer client.Close()
	resp, err := client.CreateNetworkOptions(context.Background(), name, req.Driver, req.Subnet, req.Gateway)
	if err != nil {
		return "", err
	}
	return resp.ID, nil
}

func (m *DockerManageType) RemoveNetwork(id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("network id is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.RemoveNetwork(context.Background(), id)
}

func (m *DockerManageType) ConnectNetwork(req dockerApiStructs.NetworkConnectReq) error {
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.ConnectNetwork(context.Background(), strings.TrimSpace(req.ID), strings.TrimSpace(req.ContainerID), req.Aliases)
}

func (m *DockerManageType) DisconnectNetwork(req dockerApiStructs.NetworkDisconnectReq) error {
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.DisconnectNetwork(context.Background(), strings.TrimSpace(req.ID), strings.TrimSpace(req.ContainerID), req.Force)
}

func (m *DockerManageType) ListVolumes() ([]dockerApiStructs.VolumeInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	list, err := client.ListVolumes(context.Background())
	if err != nil {
		return nil, err
	}
	usageByName := map[string]*dockerApiStructs.VolumeUsageData{}
	if usage, usageErr := client.DiskUsage(context.Background()); usageErr == nil {
		for _, item := range usage.Volumes {
			if item.UsageData == nil {
				continue
			}
			usageByName[item.Name] = &dockerApiStructs.VolumeUsageData{
				RefCount: item.UsageData.RefCount,
				Size:     item.UsageData.Size,
			}
		}
	}
	resp := make([]dockerApiStructs.VolumeInfo, 0, len(list.Volumes))
	for _, item := range list.Volumes {
		refCount, size := int64(-1), int64(-1)
		usageData := usageByName[item.Name]
		if item.UsageData != nil {
			refCount = item.UsageData.RefCount
			size = item.UsageData.Size
			usageData = &dockerApiStructs.VolumeUsageData{
				RefCount: refCount,
				Size:     size,
			}
		} else if usageData != nil {
			refCount = usageData.RefCount
			size = usageData.Size
		}
		resp = append(resp, dockerApiStructs.VolumeInfo{
			Name:       item.Name,
			Driver:     item.Driver,
			Mountpoint: item.Mountpoint,
			CreatedAt:  item.CreatedAt,
			Scope:      item.Scope,
			Labels:     item.Labels,
			RefCount:   refCount,
			Size:       size,
			UsageData:  usageData,
		})
	}
	return resp, nil
}

func (m *DockerManageType) CreateVolume(req dockerApiStructs.VolumeCreateReq) (dockerApiStructs.VolumeInfo, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return dockerApiStructs.VolumeInfo{}, errors.New("volume name is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.VolumeInfo{}, err
	}
	defer client.Close()
	item, err := client.CreateVolume(context.Background(), name, req.Driver, req.Labels)
	if err != nil {
		return dockerApiStructs.VolumeInfo{}, err
	}
	return dockerApiStructs.VolumeInfo{
		Name:       item.Name,
		Driver:     item.Driver,
		Mountpoint: item.Mountpoint,
		CreatedAt:  item.CreatedAt,
		Scope:      item.Scope,
		Labels:     item.Labels,
	}, nil
}

func (m *DockerManageType) RemoveVolume(name string, force bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("volume name is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer client.Close()
	return client.RemoveVolume(context.Background(), name, force)
}

func (m *DockerManageType) PruneVolumes() (dockerApiStructs.VolumePruneResp, error) {
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.VolumePruneResp{}, err
	}
	defer client.Close()
	report, err := client.PruneVolumes(context.Background())
	if err != nil {
		return dockerApiStructs.VolumePruneResp{}, err
	}
	return dockerApiStructs.VolumePruneResp{
		VolumesDeleted: report.VolumesDeleted,
		SpaceReclaimed: report.SpaceReclaimed,
	}, nil
}

func (m *DockerManageType) SystemInfo() (dockerApiStructs.SystemInfoResp, error) {
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}
	defer client.Close()
	ctx := context.Background()
	info, err := client.Info(ctx)
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}
	version, err := client.ServerVersion(ctx)
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}
	usage, err := client.DiskUsage(ctx)
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}
	networks, err := client.ListNetworks(ctx)
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}
	volumes, err := client.ListVolumes(ctx)
	if err != nil {
		return dockerApiStructs.SystemInfoResp{}, err
	}

	resp := dockerApiStructs.SystemInfoResp{
		Version:     version.Version,
		APIVersion:  version.APIVersion,
		OS:          version.Os,
		Arch:        version.Arch,
		CPUs:        info.NCPU,
		MemoryTotal: info.MemTotal,
		Containers: dockerApiStructs.SystemContainerCount{
			Total:   info.Containers,
			Running: info.ContainersRunning,
			Paused:  info.ContainersPaused,
			Stopped: info.ContainersStopped,
		},
		Images:   len(usage.Images),
		Networks: len(networks),
		Volumes:  len(volumes.Volumes),
	}
	for _, image := range usage.Images {
		resp.DiskUsage.Images.Total++
		if image.Containers > 0 {
			resp.DiskUsage.Images.Active++
		} else {
			resp.DiskUsage.Images.Reclaimable += image.Size
		}
		resp.DiskUsage.Images.Size += image.Size
	}
	for _, item := range usage.Containers {
		resp.DiskUsage.Containers.Total++
		if item.State == "running" {
			resp.DiskUsage.Containers.Active++
		} else {
			resp.DiskUsage.Containers.Reclaimable += item.SizeRw
		}
		resp.DiskUsage.Containers.Size += item.SizeRw
	}
	for _, item := range usage.Volumes {
		resp.DiskUsage.Volumes.Total++
		if item.UsageData == nil {
			continue
		}
		if item.UsageData.RefCount > 0 {
			resp.DiskUsage.Volumes.Active++
		} else if item.UsageData.Size > 0 {
			resp.DiskUsage.Volumes.Reclaimable += item.UsageData.Size
		}
		if item.UsageData.Size > 0 {
			resp.DiskUsage.Volumes.Size += item.UsageData.Size
		}
	}
	for _, item := range usage.BuildCache {
		resp.DiskUsage.BuildCache.Total++
		if item.InUse {
			resp.DiskUsage.BuildCache.Active++
		} else {
			resp.DiskUsage.BuildCache.Reclaimable += item.Size
		}
		resp.DiskUsage.BuildCache.Size += item.Size
	}
	return resp, nil
}

func (m *DockerManageType) SystemPrune(req dockerApiStructs.SystemPruneReq) (dockerApiStructs.SystemPruneResp, error) {
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.SystemPruneResp{}, err
	}
	defer client.Close()
	ctx := context.Background()
	resp := dockerApiStructs.SystemPruneResp{}
	if req.Containers {
		report, err := client.PruneContainers(ctx)
		if err != nil {
			return resp, err
		}
		resp.Containers = dockerApiStructs.SpaceReclaimed{Deleted: report.ContainersDeleted, SpaceReclaimed: report.SpaceReclaimed}
	}
	if req.Images {
		report, err := client.PruneImages(ctx, false)
		if err != nil {
			return resp, err
		}
		for _, item := range report.ImagesDeleted {
			resp.Images.Deleted = append(resp.Images.Deleted, item.Deleted+item.Untagged)
		}
		resp.Images.SpaceReclaimed = report.SpaceReclaimed
	}
	if req.Networks {
		report, err := client.PruneNetworks(ctx)
		if err != nil {
			return resp, err
		}
		resp.Networks.Deleted = report.NetworksDeleted
	}
	if req.Volumes {
		report, err := client.PruneVolumes(ctx)
		if err != nil {
			return resp, err
		}
		resp.Volumes = dockerApiStructs.SpaceReclaimed{Deleted: report.VolumesDeleted, SpaceReclaimed: report.SpaceReclaimed}
	}
	if req.BuildCache {
		report, err := client.PruneBuildCache(ctx)
		if err != nil {
			return resp, err
		}
		resp.BuildCache = dockerApiStructs.SpaceReclaimed{Deleted: report.CachesDeleted, SpaceReclaimed: report.SpaceReclaimed}
	}
	resp.SpaceReclaimed = resp.Containers.SpaceReclaimed +
		resp.Images.SpaceReclaimed +
		resp.Volumes.SpaceReclaimed +
		resp.BuildCache.SpaceReclaimed
	return resp, nil
}

func (m *DockerManageType) ListComposeProjects() ([]dockerApiStructs.ComposeProjectInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	containers, err := client.ListAllContainers()
	if err != nil {
		return nil, err
	}
	projects := map[string]*dockerApiStructs.ComposeProjectInfo{}
	for _, item := range containers {
		projectName := item.Labels[composeProjectLabel]
		if projectName == "" {
			continue
		}
		project, ok := projects[projectName]
		if !ok {
			configFiles := []string{}
			if raw := item.Labels[composeConfigFilesLabel]; raw != "" {
				for _, file := range strings.Split(raw, ",") {
					if trimmed := strings.TrimSpace(file); trimmed != "" {
						configFiles = append(configFiles, trimmed)
					}
				}
			}
			project = &dockerApiStructs.ComposeProjectInfo{
				Name:        projectName,
				WorkingDir:  item.Labels[composeWorkingDirLabel],
				ConfigFiles: configFiles,
				Services:    []dockerApiStructs.ComposeServiceInfo{},
			}
			projects[projectName] = project
		}
		project.Services = append(project.Services, dockerApiStructs.ComposeServiceInfo{
			Name:        item.Labels[composeServiceLabel],
			ContainerID: item.ID,
			State:       item.State,
			Status:      item.Status,
			Image:       item.Image,
		})
	}
	result := make([]dockerApiStructs.ComposeProjectInfo, 0, len(projects))
	for _, project := range projects {
		sort.Slice(project.Services, func(i, j int) bool {
			return project.Services[i].Name < project.Services[j].Name
		})
		result = append(result, *project)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result, nil
}

func (m *DockerManageType) ComposeAction(name, action string) ([]dockerApiStructs.ContainerActionResult, error) {
	name = strings.TrimSpace(name)
	action = strings.ToLower(strings.TrimSpace(action))
	if name == "" {
		return nil, errors.New("compose project name is required")
	}
	switch action {
	case "start", "stop", "restart":
	default:
		return nil, errors.New("unsupported compose action")
	}
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	containers, err := client.ListContainersByLabel(context.Background(), composeProjectLabel+"="+name)
	if err != nil {
		return nil, err
	}
	results := make([]dockerApiStructs.ContainerActionResult, 0, len(containers))
	for _, item := range containers {
		result := dockerApiStructs.ContainerActionResult{ID: item.ID}
		result.Error = ""
		if err := runContainerAction(context.Background(), client, item.ID, action, false, false); err != nil {
			result.Error = err.Error()
		} else {
			result.Success = true
		}
		results = append(results, result)
	}
	return results, nil
}

func (m *DockerManageType) ComposeLogs(req dockerApiStructs.ComposeLogsReq) (dockerApiStructs.ComposeLogsResp, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return dockerApiStructs.ComposeLogsResp{}, errors.New("compose project name is required")
	}
	client, err := docker.NewClient()
	if err != nil {
		return dockerApiStructs.ComposeLogsResp{}, err
	}
	defer client.Close()
	ctx := context.Background()
	containers, err := client.ListContainersByLabel(ctx, composeProjectLabel+"="+name)
	if err != nil {
		return dockerApiStructs.ComposeLogsResp{}, err
	}
	resp := dockerApiStructs.ComposeLogsResp{
		NextSince: time.Now().UTC().Format(time.RFC3339Nano),
		Services:  make([]dockerApiStructs.ComposeServiceLogs, 0, len(containers)),
	}
	for _, item := range containers {
		serviceLogs := dockerApiStructs.ComposeServiceLogs{
			Service:     item.Labels[composeServiceLabel],
			ContainerID: item.ID,
			Lines:       []string{},
		}
		lines, _, err := client.ContainerLogs(ctx, item.ID, req.Tail, req.Since, req.Timestamps)
		if err != nil {
			serviceLogs.Error = err.Error()
		} else {
			serviceLogs.Lines = lines
		}
		resp.Services = append(resp.Services, serviceLogs)
	}
	sort.Slice(resp.Services, func(i, j int) bool {
		return resp.Services[i].Service < resp.Services[j].Service
	})
	return resp, nil
}

func (m *DockerManageType) ListEvents(since, until int64, limit int) ([]dockerApiStructs.DockerEventInfo, error) {
	client, err := docker.NewClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()
	messages, err := client.Events(context.Background(), since, until, limit)
	if err != nil {
		return nil, err
	}
	resp := make([]dockerApiStructs.DockerEventInfo, 0, len(messages))
	for _, item := range messages {
		name := item.Actor.Attributes["name"]
		if name == "" {
			name = item.Actor.Attributes["image"]
		}
		resp = append(resp, dockerApiStructs.DockerEventInfo{
			Time:       item.Time,
			Type:       string(item.Type),
			Action:     string(item.Action),
			ActorID:    item.Actor.ID,
			ActorName:  name,
			Attributes: item.Actor.Attributes,
		})
	}
	return resp, nil
}

// ValidateContainerPath ensures paths are absolute and do not contain "..".
func ValidateContainerPath(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "/"
	}
	if !strings.HasPrefix(value, "/") {
		return "", errors.New("path must be absolute")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == ".." {
			return "", errors.New("path traversal is not allowed")
		}
	}
	return path.Clean(value), nil
}
