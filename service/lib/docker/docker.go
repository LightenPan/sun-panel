package docker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/jsonmessage"
)

type Client struct {
	cli *client.Client
}

func NewClient() (Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return Client{}, err
	}

	return Client{
		cli: cli,
	}, nil
}

func NewDockerClient() (*client.Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return cli, nil
}

func (c Client) Close() {
	_ = c.cli.Close()
}

func (c Client) ListAllContainers() ([]types.Container, error) {
	var (
		options container.ListOptions
	)
	options.All = true
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func (c Client) ListContainersByName(names []string) ([]types.Container, error) {
	var (
		options  container.ListOptions
		namesMap = make(map[string]bool)
		res      []types.Container
	)
	options.All = true
	if len(names) > 0 {
		var array []filters.KeyValuePair
		for _, n := range names {
			namesMap["/"+n] = true
			array = append(array, filters.Arg("name", n))
		}
		options.Filters = filters.NewArgs(array...)
	}
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return nil, err
	}
	for _, con := range containers {
		if _, ok := namesMap[con.Names[0]]; ok {
			res = append(res, con)
		}
	}
	return res, nil
}

func (c Client) GetContainerByName(name string) (types.Container, error) {
	var (
		options container.ListOptions
		res     types.Container
	)
	options.All = true
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return res, err
	}
	for _, con := range containers {
		if con.Names[0] == "/"+name {
			res = con
			return res, nil
		}
	}
	return res, errors.New("not found")
}

func (c Client) CreateNetwork(name string) error {
	_, err := c.cli.NetworkCreate(context.Background(), name, types.NetworkCreate{
		Driver: "bridge",
	})
	return err
}

func (c Client) DeleteImage(imageID string) error {
	if _, err := c.cli.ImageRemove(context.Background(), imageID, types.ImageRemoveOptions{Force: true}); err != nil {
		return err
	}
	return nil
}

func (c Client) InspectContainer(containerID string) (types.ContainerJSON, error) {
	return c.cli.ContainerInspect(context.Background(), containerID)
}

func (c Client) PullImage(imageName string, force bool) error {
	if !force {
		exist, err := c.CheckImageExist(imageName)
		if err != nil {
			return err
		}
		if exist {
			return nil
		}
	}
	if _, err := c.cli.ImagePull(context.Background(), imageName, types.ImagePullOptions{}); err != nil {
		return err
	}
	return nil
}

func (c Client) GetImageIDByName(imageName string) (string, error) {
	filter := filters.NewArgs()
	filter.Add("reference", imageName)
	list, err := c.cli.ImageList(context.Background(), types.ImageListOptions{
		Filters: filter,
	})
	if err != nil {
		return "", err
	}
	if len(list) > 0 {
		return list[0].ID, nil
	}
	return "", nil
}

func (c Client) CheckImageExist(imageName string) (bool, error) {
	filter := filters.NewArgs()
	filter.Add("reference", imageName)
	list, err := c.cli.ImageList(context.Background(), types.ImageListOptions{
		Filters: filter,
	})
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

func (c Client) NetworkExist(name string) bool {
	var options types.NetworkListOptions
	options.Filters = filters.NewArgs(filters.Arg("name", name))
	networks, err := c.cli.NetworkList(context.Background(), options)
	if err != nil {
		return false
	}
	return len(networks) > 0
}

// PullImageWithProgress pulls an image and consumes the pull stream until it
// is finished. onMessage receives human readable progress messages and may be
// nil.
func (c Client) PullImageWithProgress(ctx context.Context, imageName string, onMessage func(string)) error {
	reader, err := c.cli.ImagePull(ctx, imageName, types.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer reader.Close()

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

func pullMessageText(msg jsonmessage.JSONMessage) string {
	text := msg.Status
	if text == "" {
		text = msg.ProgressMessage
	}
	if text == "" {
		text = msg.Stream
	}
	if msg.ID != "" && text != "" {
		text = msg.ID + ": " + text
	}
	if msg.Progress != nil && msg.Progress.Total > 0 {
		text = fmt.Sprintf("%s (%d/%d)", text, msg.Progress.Current, msg.Progress.Total)
	}
	return text
}

// InspectImage returns the local image configuration.
func (c Client) InspectImage(ctx context.Context, imageName string) (types.ImageInspect, error) {
	info, _, err := c.cli.ImageInspectWithRaw(ctx, imageName)
	return info, err
}

// CreateContainer creates a container. The Docker daemon generates an error
// when the name is already in use.
func (c Client) CreateContainer(ctx context.Context, name string, config *container.Config, hostConfig *container.HostConfig) (container.CreateResponse, error) {
	return c.cli.ContainerCreate(ctx, config, hostConfig, nil, nil, name)
}

// StartContainer starts a container.
func (c Client) StartContainer(ctx context.Context, containerID string) error {
	return c.cli.ContainerStart(ctx, containerID, container.StartOptions{})
}

// StopContainer stops a container with the given grace period in seconds.
func (c Client) StopContainer(ctx context.Context, containerID string, timeoutSeconds int) error {
	timeout := timeoutSeconds
	return c.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

// RemoveContainer removes a container. Volumes and links are never removed.
func (c Client) RemoveContainer(ctx context.Context, containerID string, force bool) error {
	return c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{
		Force:         force,
		RemoveVolumes: false,
		RemoveLinks:   false,
	})
}

// ListContainersByLabel lists all containers (in any state) matching a label.
func (c Client) ListContainersByLabel(ctx context.Context, label string) ([]types.Container, error) {
	options := container.ListOptions{
		All:     true,
		Filters: filters.NewArgs(filters.Arg("label", label)),
	}
	return c.cli.ContainerList(ctx, options)
}

// ContainerExists reports whether a container with the given name or ID
// exists.
func (c Client) ContainerExists(ctx context.Context, nameOrID string) (bool, error) {
	if nameOrID == "" {
		return false, nil
	}
	if _, err := c.cli.ContainerInspect(ctx, nameOrID); err != nil {
		if client.IsErrNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
