package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/api/types/system"
	"github.com/docker/docker/api/types/volume"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/jsonmessage"
	"github.com/docker/docker/pkg/stdcopy"
)

// RestartContainer restarts a container.
func (c Client) RestartContainer(ctx context.Context, containerID string, timeoutSeconds int) error {
	timeout := timeoutSeconds
	return c.cli.ContainerRestart(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

// PauseContainer pauses a running container.
func (c Client) PauseContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerPause(ctx, containerID)
}

// UnpauseContainer resumes a paused container.
func (c Client) UnpauseContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerUnpause(ctx, containerID)
}

// KillContainer sends a signal to a container. An empty signal uses SIGKILL.
func (c Client) KillContainer(ctx context.Context, containerID, signal string) error {
	return c.cli.ContainerKill(ctx, containerID, signal)
}

// RenameContainer renames a container.
func (c Client) RenameContainer(ctx context.Context, containerID, name string) error {
	return c.cli.ContainerRename(ctx, containerID, name)
}

// RemoveContainerWithOptions removes a container and optionally its anonymous volumes.
func (c Client) RemoveContainerWithOptions(ctx context.Context, containerID string, force, removeVolumes bool) error {
	return c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force:         force,
		RemoveVolumes: removeVolumes,
		RemoveLinks:   false,
	})
}

// ContainerLogs returns the last log lines. The second return value can be
// persisted by the caller and passed as since on the next call.
func (c Client) ContainerLogs(ctx context.Context, containerID string, tail int, since string, timestamps bool) ([]string, string, error) {
	if tail < 1 {
		tail = 200
	}
	if tail > 2000 {
		tail = 2000
	}

	inspect, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return nil, "", err
	}

	reader, err := c.cli.ContainerLogs(ctx, containerID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Since:      since,
		Timestamps: timestamps,
		Tail:       strconv.Itoa(tail),
		Follow:     false,
	})
	if err != nil {
		return nil, "", err
	}
	defer reader.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if inspect.Config != nil && inspect.Config.Tty {
		if _, err := io.Copy(&stdout, reader); err != nil {
			return nil, "", err
		}
	} else {
		if _, err := stdcopy.StdCopy(&stdout, &stderr, reader); err != nil {
			return nil, "", err
		}
	}

	content := stdout.String()
	if stderr.Len() > 0 {
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += stderr.String()
	}
	content = strings.TrimRight(content, "\r\n")
	lines := []string{}
	if content != "" {
		lines = strings.Split(content, "\n")
		for i := range lines {
			lines[i] = strings.TrimSuffix(lines[i], "\r")
		}
	}
	if len(lines) > tail {
		lines = lines[len(lines)-tail:]
	}
	nextSince := time.Now().UTC().Format(time.RFC3339Nano)
	return lines, nextSince, nil
}

// ListImages lists local images.
func (c Client) ListImages(ctx context.Context) ([]image.Summary, error) {
	return c.cli.ImageList(ctx, types.ImageListOptions{All: false})
}

// PullImageWithProgressAuth pulls an image with optional registry auth and
// consumes the progress stream.
func (c Client) PullImageWithProgressAuth(ctx context.Context, imageName, registryAuth string, onMessage func(string)) error {
	reader, err := c.cli.ImagePull(ctx, imageName, types.ImagePullOptions{
		RegistryAuth: registryAuth,
	})
	if err != nil {
		return err
	}
	defer reader.Close()
	return consumePullStream(reader, onMessage)
}

func consumePullStream(reader io.Reader, onMessage func(string)) error {
	decoder := json.NewDecoder(reader)
	for {
		var msg jsonmessage.JSONMessage
		if err := decoder.Decode(&msg); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if msg.Error != nil {
			return msg.Error
		}
		if msg.ErrorMessage != "" {
			return errors.New(msg.ErrorMessage)
		}
		if onMessage != nil {
			if text := pullMessageText(msg); text != "" {
				onMessage(text)
			}
		}
	}
}

// RemoveImage removes an image.
func (c Client) RemoveImage(ctx context.Context, imageID string, force bool) ([]image.DeleteResponse, error) {
	return c.cli.ImageRemove(ctx, imageID, types.ImageRemoveOptions{
		Force:         force,
		PruneChildren: true,
	})
}

// PruneImages removes dangling images.
func (c Client) PruneImages(ctx context.Context, danglingOnly bool) (types.ImagesPruneReport, error) {
	args := filters.NewArgs()
	if danglingOnly {
		args.Add("dangling", "true")
	}
	return c.cli.ImagesPrune(ctx, args)
}

// TagImage adds a new tag to an image.
func (c Client) TagImage(ctx context.Context, source, target string) error {
	return c.cli.ImageTag(ctx, source, target)
}

// DistributionInspect returns registry manifest information for an image.
func (c Client) DistributionInspect(ctx context.Context, reference, registryAuth string) (registry.DistributionInspect, error) {
	return c.cli.DistributionInspect(ctx, reference, registryAuth)
}

// RegistryLogin authenticates against a registry.
func (c Client) RegistryLogin(ctx context.Context, auth registry.AuthConfig) (registry.AuthenticateOKBody, error) {
	return c.cli.RegistryLogin(ctx, auth)
}

// ListNetworks returns Docker networks.
func (c Client) ListNetworks(ctx context.Context) ([]types.NetworkResource, error) {
	return c.cli.NetworkList(ctx, types.NetworkListOptions{})
}

// CreateNetwork creates a network with optional subnet and gateway.
func (c Client) CreateNetworkOptions(ctx context.Context, name, driver, subnet, gateway string) (types.NetworkCreateResponse, error) {
	if strings.TrimSpace(driver) == "" {
		driver = "bridge"
	}
	create := types.NetworkCreate{
		Driver: driver,
	}
	if strings.TrimSpace(subnet) != "" || strings.TrimSpace(gateway) != "" {
		create.IPAM = &network.IPAM{
			Config: []network.IPAMConfig{{
				Subnet:  strings.TrimSpace(subnet),
				Gateway: strings.TrimSpace(gateway),
			}},
		}
	}
	return c.cli.NetworkCreate(ctx, name, create)
}

// RemoveNetwork removes a network.
func (c Client) RemoveNetwork(ctx context.Context, networkID string) error {
	return c.cli.NetworkRemove(ctx, networkID)
}

// ConnectNetwork connects a container to a network.
func (c Client) ConnectNetwork(ctx context.Context, networkID, containerID string, aliases []string) error {
	return c.cli.NetworkConnect(ctx, networkID, containerID, &network.EndpointSettings{
		Aliases: aliases,
	})
}

// DisconnectNetwork disconnects a container from a network.
func (c Client) DisconnectNetwork(ctx context.Context, networkID, containerID string, force bool) error {
	return c.cli.NetworkDisconnect(ctx, networkID, containerID, force)
}

// ListVolumes returns Docker volumes.
func (c Client) ListVolumes(ctx context.Context) (volume.ListResponse, error) {
	return c.cli.VolumeList(ctx, volume.ListOptions{})
}

// CreateVolume creates a Docker volume.
func (c Client) CreateVolume(ctx context.Context, name, driver string, labels map[string]string) (volume.Volume, error) {
	return c.cli.VolumeCreate(ctx, volume.CreateOptions{
		Name:   name,
		Driver: driver,
		Labels: labels,
	})
}

// RemoveVolume removes a Docker volume.
func (c Client) RemoveVolume(ctx context.Context, name string, force bool) error {
	return c.cli.VolumeRemove(ctx, name, force)
}

// PruneVolumes removes unused volumes.
func (c Client) PruneVolumes(ctx context.Context) (types.VolumesPruneReport, error) {
	return c.cli.VolumesPrune(ctx, filters.NewArgs())
}

// ServerVersion returns daemon version information.
func (c Client) ServerVersion(ctx context.Context) (types.Version, error) {
	return c.cli.ServerVersion(ctx)
}

// Info returns daemon information.
func (c Client) Info(ctx context.Context) (system.Info, error) {
	return c.cli.Info(ctx)
}

// DiskUsage returns Docker disk usage information.
func (c Client) DiskUsage(ctx context.Context) (types.DiskUsage, error) {
	return c.cli.DiskUsage(ctx, types.DiskUsageOptions{})
}

// PruneContainers removes stopped containers.
func (c Client) PruneContainers(ctx context.Context) (types.ContainersPruneReport, error) {
	return c.cli.ContainersPrune(ctx, filters.NewArgs())
}

// PruneNetworks removes unused networks.
func (c Client) PruneNetworks(ctx context.Context) (types.NetworksPruneReport, error) {
	return c.cli.NetworksPrune(ctx, filters.NewArgs())
}

// PruneBuildCache removes build cache.
func (c Client) PruneBuildCache(ctx context.Context) (*types.BuildCachePruneReport, error) {
	return c.cli.BuildCachePrune(ctx, types.BuildCachePruneOptions{All: true})
}

// Events returns Docker events in a bounded time window.
func (c Client) Events(ctx context.Context, since, until int64, limit int) ([]events.Message, error) {
	if limit < 1 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	if since <= 0 {
		since = time.Now().Add(-5 * time.Minute).Unix()
	}
	options := types.EventsOptions{Since: strconv.FormatInt(since, 10)}
	if until > 0 {
		options.Until = strconv.FormatInt(until, 10)
	}

	eventCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	messages, errs := c.cli.Events(eventCtx, options)
	result := make([]events.Message, 0, limit)
	for len(result) < limit {
		select {
		case msg, ok := <-messages:
			if !ok {
				return result, nil
			}
			result = append(result, msg)
		case err := <-errs:
			if err != nil && !strings.Contains(err.Error(), "context deadline exceeded") && err != context.Canceled {
				return result, err
			}
			return result, nil
		case <-eventCtx.Done():
			return result, nil
		}
	}
	return result, nil
}

// ExecCreate creates an interactive exec instance.
func (c Client) ExecCreate(ctx context.Context, containerID string, config types.ExecConfig) (types.IDResponse, error) {
	return c.cli.ContainerExecCreate(ctx, containerID, config)
}

// ExecAttach attaches to an exec instance.
func (c Client) ExecAttach(ctx context.Context, execID string) (types.HijackedResponse, error) {
	return c.cli.ContainerExecAttach(ctx, execID, types.ExecStartCheck{Tty: true})
}

// ExecResize changes the terminal size of an exec instance.
func (c Client) ExecResize(ctx context.Context, execID string, rows, cols uint) error {
	return c.cli.ContainerExecResize(ctx, execID, container.ResizeOptions{
		Height: rows,
		Width:  cols,
	})
}

// RawClient exposes the underlying Docker client for archive and terminal
// operations that need the low-level API.
func (c Client) RawClient() *client.Client {
	return c.cli
}
