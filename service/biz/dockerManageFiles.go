package biz

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"time"

	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/lib/docker"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

const containerFileMaxSize = 20 * 1024 * 1024

func (m *DockerManageType) ListContainerFiles(id, containerPath string) (dockerApiStructs.ContainerFileListResp, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return dockerApiStructs.ContainerFileListResp{}, errors.New("container id is required")
	}
	containerPath, err := ValidateContainerPath(containerPath)
	if err != nil {
		return dockerApiStructs.ContainerFileListResp{}, err
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return dockerApiStructs.ContainerFileListResp{}, err
	}
	defer raw.Close()

	reader, stat, err := raw.CopyFromContainer(context.Background(), id, containerPath)
	if err != nil {
		return dockerApiStructs.ContainerFileListResp{}, err
	}
	defer reader.Close()

	resp := dockerApiStructs.ContainerFileListResp{Path: containerPath, Entries: []dockerApiStructs.ContainerFileEntry{}}
	if !stat.Mode.IsDir() {
		resp.Entries = append(resp.Entries, containerFileEntry(path.Base(containerPath), containerPath, stat.Size, stat.Mode.String(), stat.Mtime))
		return resp, nil
	}

	entries := map[string]dockerApiStructs.ContainerFileEntry{}
	base := path.Base(containerPath)
	if containerPath == "/" {
		base = ""
	}
	tr := tar.NewReader(reader)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return dockerApiStructs.ContainerFileListResp{}, err
		}
		name := strings.TrimPrefix(header.Name, "./")
		name = strings.TrimSuffix(name, "/")
		if name == "" || name == "." || name == base {
			continue
		}
		relative := name
		if base != "" {
			prefix := base + "/"
			if !strings.HasPrefix(name, prefix) {
				continue
			}
			relative = strings.TrimPrefix(name, prefix)
		} else {
			relative = strings.TrimPrefix(name, "/")
		}
		if relative == "" || strings.Contains(relative, "/") {
			continue
		}
		entryType := "file"
		if header.Typeflag == tar.TypeDir {
			entryType = "directory"
		} else if header.Typeflag == tar.TypeSymlink {
			entryType = "symlink"
		}
		entries[relative] = containerFileEntry(
			relative,
			path.Join(containerPath, relative),
			header.Size,
			header.FileInfo().Mode().String(),
			header.ModTime,
		)
		if entryType == "directory" {
			item := entries[relative]
			item.Type = entryType
			entries[relative] = item
		} else if entryType == "symlink" {
			item := entries[relative]
			item.Type = entryType
			entries[relative] = item
		}
	}
	for _, item := range entries {
		resp.Entries = append(resp.Entries, item)
	}
	sort.Slice(resp.Entries, func(i, j int) bool {
		if resp.Entries[i].Type != resp.Entries[j].Type {
			return resp.Entries[i].Type == "directory"
		}
		return resp.Entries[i].Name < resp.Entries[j].Name
	})
	return resp, nil
}

func containerFileEntry(name, fullPath string, size int64, mode string, modified time.Time) dockerApiStructs.ContainerFileEntry {
	entryType := "file"
	if strings.HasPrefix(mode, "d") {
		entryType = "directory"
	}
	return dockerApiStructs.ContainerFileEntry{
		Name:     name,
		Path:     fullPath,
		Type:     entryType,
		Size:     size,
		Mode:     mode,
		Modified: modified.UTC().Format(time.RFC3339),
	}
}

func (m *DockerManageType) ReadContainerFile(id, containerPath string) (dockerApiStructs.ContainerFileReadResp, error) {
	id = strings.TrimSpace(id)
	containerPath, err := ValidateContainerPath(containerPath)
	if err != nil {
		return dockerApiStructs.ContainerFileReadResp{}, err
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return dockerApiStructs.ContainerFileReadResp{}, err
	}
	defer raw.Close()

	reader, stat, err := raw.CopyFromContainer(context.Background(), id, containerPath)
	if err != nil {
		return dockerApiStructs.ContainerFileReadResp{}, err
	}
	defer reader.Close()
	if stat.Mode.IsDir() {
		return dockerApiStructs.ContainerFileReadResp{}, errors.New("path is a directory")
	}
	tr := tar.NewReader(reader)
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return dockerApiStructs.ContainerFileReadResp{}, err
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			continue
		}
		if header.Size > containerFileMaxSize {
			return dockerApiStructs.ContainerFileReadResp{}, errors.New("file exceeds 20 MiB")
		}
		content, err := io.ReadAll(io.LimitReader(tr, containerFileMaxSize+1))
		if err != nil {
			return dockerApiStructs.ContainerFileReadResp{}, err
		}
		if len(content) > containerFileMaxSize {
			return dockerApiStructs.ContainerFileReadResp{}, errors.New("file exceeds 20 MiB")
		}
		return dockerApiStructs.ContainerFileReadResp{
			Name:     path.Base(containerPath),
			Encoding: "base64",
			Content:  base64.StdEncoding.EncodeToString(content),
		}, nil
	}
	return dockerApiStructs.ContainerFileReadResp{}, errors.New("file not found in archive")
}

func (m *DockerManageType) WriteContainerFile(req dockerApiStructs.ContainerFileWriteReq) error {
	id := strings.TrimSpace(req.ID)
	containerDir, err := ValidateContainerPath(req.Path)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || name == "." || name == ".." || strings.Contains(name, "/") || strings.ContainsRune(name, '\x00') {
		return errors.New("invalid file name")
	}
	if req.Encoding != "" && req.Encoding != "base64" {
		return errors.New("only base64 encoding is supported")
	}
	content, err := base64.StdEncoding.DecodeString(req.Content)
	if err != nil {
		return err
	}
	if len(content) > containerFileMaxSize {
		return errors.New("file exceeds 20 MiB")
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return err
	}
	defer raw.Close()
	target := path.Join(containerDir, name)
	if !req.Overwrite {
		reader, _, statErr := raw.CopyFromContainer(context.Background(), id, target)
		if statErr == nil {
			_ = reader.Close()
			return errors.New("file already exists")
		}
	}

	var archive bytes.Buffer
	tw := tar.NewWriter(&archive)
	if err := tw.WriteHeader(&tar.Header{
		Name: name,
		Mode: 0644,
		Size: int64(len(content)),
	}); err != nil {
		return err
	}
	if _, err := tw.Write(content); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return raw.CopyToContainer(context.Background(), id, containerDir, bytes.NewReader(archive.Bytes()), types.CopyToContainerOptions{})
}

func (m *DockerManageType) MakeContainerDirectory(id, containerPath string) error {
	id = strings.TrimSpace(id)
	containerPath, err := ValidateContainerPath(containerPath)
	if err != nil {
		return err
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return err
	}
	defer raw.Close()
	return runContainerCommand(raw, id, []string{"mkdir", "-p", containerPath})
}

func (m *DockerManageType) RenameContainerPath(id, containerPath, newName string) error {
	containerPath, err := ValidateContainerPath(containerPath)
	if err != nil {
		return err
	}
	newName = strings.TrimSpace(newName)
	if newName == "" || newName == "." || newName == ".." || strings.Contains(newName, "/") {
		return errors.New("invalid new file name")
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return err
	}
	defer raw.Close()
	target := path.Join(path.Dir(containerPath), newName)
	return runContainerCommand(raw, id, []string{"mv", containerPath, target})
}

func (m *DockerManageType) DeleteContainerPath(id, containerPath string, recursive bool) error {
	containerPath, err := ValidateContainerPath(containerPath)
	if err != nil {
		return err
	}
	if containerPath == "/" {
		return errors.New("cannot delete container root")
	}
	raw, err := docker.NewDockerClient()
	if err != nil {
		return err
	}
	defer raw.Close()
	if recursive {
		return runContainerCommand(raw, id, []string{"rm", "-rf", containerPath})
	}
	return runContainerCommand(raw, id, []string{"rm", "-f", containerPath})
}

func runContainerCommand(raw *client.Client, containerID string, cmd []string) error {
	ctx := context.Background()
	execCreated, err := raw.ContainerExecCreate(ctx, containerID, types.ExecConfig{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
	})
	if err != nil {
		return err
	}
	attach, err := raw.ContainerExecAttach(ctx, execCreated.ID, types.ExecStartCheck{})
	if err != nil {
		return err
	}
	defer attach.Close()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	_, _ = stdcopy.StdCopy(&stdout, &stderr, attach.Reader)
	for {
		inspect, err := raw.ContainerExecInspect(ctx, execCreated.ID)
		if err != nil {
			return err
		}
		if !inspect.Running {
			if inspect.ExitCode != 0 {
				message := strings.TrimSpace(stderr.String())
				if message == "" {
					message = strings.TrimSpace(stdout.String())
				}
				if message == "" {
					message = fmt.Sprintf("command exited with code %d", inspect.ExitCode)
				}
				return errors.New(message)
			}
			return nil
		}
		time.Sleep(20 * time.Millisecond)
	}
}
