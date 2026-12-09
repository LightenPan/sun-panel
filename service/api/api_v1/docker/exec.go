package docker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/lib/docker"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var dockerExecUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin == "" {
			return true
		}
		parsed, err := url.Parse(origin)
		return err == nil && parsed.Host == r.Host
	},
}

func (a *Container) ExecWebSocket(c *gin.Context) {
	if _, ok := getAdminFromCToken(c.Query("token")); !ok {
		c.String(http.StatusForbidden, "forbidden")
		return
	}
	containerID := strings.TrimSpace(c.Query("id"))
	if containerID == "" {
		c.String(http.StatusBadRequest, "container id is required")
		return
	}
	shell := strings.TrimSpace(c.Query("shell"))
	if shell == "" {
		shell = "/bin/sh"
	}
	cols := parseUintQuery(c.Query("cols"), 120)
	rows := parseUintQuery(c.Query("rows"), 30)

	dockerClient, err := docker.NewDockerClient()
	if err != nil {
		c.String(http.StatusBadGateway, err.Error())
		return
	}
	defer dockerClient.Close()
	ctx := context.Background()
	execCreated, err := dockerClient.ContainerExecCreate(ctx, containerID, types.ExecConfig{
		Tty:          true,
		AttachStdin:  true,
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          []string{shell},
	})
	if err != nil {
		c.String(http.StatusBadGateway, err.Error())
		return
	}
	consoleSize := [2]uint{rows, cols}
	attach, err := dockerClient.ContainerExecAttach(ctx, execCreated.ID, types.ExecStartCheck{
		Tty:         true,
		ConsoleSize: &consoleSize,
	})
	if err != nil {
		c.String(http.StatusBadGateway, err.Error())
		return
	}
	defer attach.Close()

	ws, err := dockerExecUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	var wsWriteMu sync.Mutex
	writeWS := func(messageType int, payload []byte) error {
		wsWriteMu.Lock()
		defer wsWriteMu.Unlock()
		return ws.WriteMessage(messageType, payload)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := attach.Reader.Read(buf)
			if n > 0 {
				if writeErr := writeWS(websocket.BinaryMessage, buf[:n]); writeErr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			return
		default:
		}
		_, payload, err := ws.ReadMessage()
		if err != nil {
			return
		}
		var message dockerApiStructs.ContainerExecMessage
		if json.Unmarshal(payload, &message) == nil && message.Type != "" {
			switch message.Type {
			case "resize":
				if message.Cols > 0 && message.Rows > 0 {
					_ = dockerClient.ContainerExecResize(ctx, execCreated.ID, container.ResizeOptions{
						Width:  message.Cols,
						Height: message.Rows,
					})
				}
			case "input":
				_, _ = attach.Conn.Write([]byte(message.Data))
			default:
				_, _ = attach.Conn.Write(payload)
			}
			continue
		}
		_, _ = attach.Conn.Write(payload)
	}
}

func parseUintQuery(value string, fallback uint) uint {
	parsed, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	if err != nil || parsed == 0 {
		return fallback
	}
	return uint(parsed)
}
