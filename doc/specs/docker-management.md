# Docker 管理功能规格

> 状态：已实现
> 适用范围：当前单 Docker Engine、Linux 容器环境
> 相关代码：`service/lib/docker/`、`service/api/api_v1/docker/`、`service/router/docker/`、`src/components/apps/Docker/`、`src/components/apps/DockerManage/`

## 1. 背景与目标

当前 Docker 管理只支持容器列表、启动/停止、基础 CPU/内存统计和添加桌面卡片。市场模块只管理带有市场标签的容器。

本次目标是补齐完整的 Docker 日常管理能力：

- 容器：查询、筛选、批量操作、详情、日志、终端、文件浏览、创建、重建。
- 镜像：列表、拉取、删除、清理、标签、更新检查、私有仓库登录。
- 网络：列表、创建、删除、连接/断开容器。
- 卷：列表、创建、删除、清理。
- Compose：按 `com.docker.compose.*` 标签聚合项目，支持项目级启停、重启和日志查看。
- Docker 概览：版本、资源数量、磁盘占用、系统清理。
- 事件与健康：最近事件、健康状态、异常退出提示。
- 保留现有 Docker 应用市场，并继续通过顶部“市场”模块访问。

## 2. 非目标

- 不实现 Swarm 服务、节点、Secret、Config 管理。
- 不实现 Docker Compose YAML 在线编辑；Compose 项目按容器标签聚合和管理。
- 不实现多 Docker Engine 主机切换。
- 不新增独立 RBAC 权限系统；继续使用管理员权限。
- 不修改现有 API 响应信封：HTTP 恒为 200，`code == 0` 表示成功。

## 3. 权限与安全

- 所有新增管理接口均要求 `middleware.LoginInterceptor + middleware.AdminInterceptor`。
- 现有公开模式下的容器状态接口保持不变。
- 所有 Docker 管理写操作只要求管理员权限，不依赖 PRO 授权；便于在当前自托管分支中完整使用。
- 前端危险操作必须二次确认：删除容器、删除镜像、删除网络、删除卷、系统清理、重建容器、终端打开。
- 文件管理限制在容器内路径，禁止通过路径穿越访问宿主机。
- 终端与文件管理默认使用 `/bin/sh`；不存在时提示用户选择可用 shell。
- 下载文件大小上限 20 MiB；上传大小上限 20 MiB。超过限制返回明确错误。
- 日志接口最多返回 2000 行/次。

## 4. 信息架构

顶层 Docker 页面继续保持：

- 管理
- 市场

“管理”模块内部使用二级页签：

1. 概览
2. 容器
3. 镜像
4. 网络
5. 卷
6. Compose
7. 事件

容器行操作：

- 详情
- 日志
- 终端
- 文件
- 启动 / 停止 / 重启
- 暂停 / 恢复
- 删除
- 添加到桌面

容器详情抽屉页签：

- 概况：ID、名称、镜像、命令、状态、健康、创建时间、重启策略、端口、网络、挂载、环境变量、标签。
- 日志：末尾行数、自动跟随、复制、下载。
- 终端：xterm.js WebSocket 终端。
- 文件：路径面包屑、列表、新建目录、上传、下载、重命名、删除。

## 5. 后端 API

### 5.1 通用约定

- 前缀：`/api/docker`
- 方法：除文件下载和 WebSocket 外均为 `POST`。
- 请求/响应用现有 `apiReturn` 和 JSON 绑定方式。
- ID 和名称均做 `strings.TrimSpace`。
- 批量操作的每个条目返回独立结果，不因单项失败中断全部操作。

### 5.2 容器列表与详情

`POST /api/docker/container/getList`

保持现有响应字段，并补充：

```json
{
  "composeProject": "media",
  "composeService": "jellyfin",
  "health": "healthy",
  "restartCount": 0,
  "labels": { "com.docker.compose.project": "media" }
}
```

`POST /api/docker/container/getDetail`

请求：`{ "id": "container id" }`

响应 `data`：

```json
{
  "id": "sha256:...",
  "name": "nginx",
  "image": "nginx:latest",
  "command": "nginx -g 'daemon off;'",
  "state": "running",
  "status": "Up 2 hours",
  "health": "healthy",
  "restartCount": 0,
  "created": "2026-01-01T00:00:00Z",
  "restartPolicy": "unless-stopped",
  "networkMode": "bridge",
  "ports": [{ "ip": "0.0.0.0", "privatePort": 80, "publicPort": 8080, "type": "tcp" }],
  "networks": [{ "name": "bridge", "ipAddress": "172.17.0.2", "gateway": "172.17.0.1" }],
  "mounts": [{ "type": "bind", "source": "/data", "destination": "/data", "readOnly": false }],
  "env": ["TZ=Asia/Shanghai"],
  "labels": { "com.docker.compose.project": "media" }
}
```

### 5.3 容器操作

`POST /api/docker/container/action`

请求：

```json
{
  "ids": ["id1", "id2"],
  "action": "start|stop|restart|pause|unpause|kill|remove",
  "force": false,
  "removeVolumes": false
}
```

响应：

```json
{
  "results": [
    { "id": "id1", "success": true },
    { "id": "id2", "success": false, "error": "..." }
  ]
}
```

保留 `/execSwitchActionByContainerID` 以兼容旧前端。

`POST /api/docker/container/rename`

请求：`{ "id": "...", "name": "new-name" }`

### 5.4 容器日志

`POST /api/docker/container/logs`

请求：

```json
{
  "id": "...",
  "tail": 200,
  "since": "2026-01-01T00:00:00Z",
  "timestamps": true
}
```

响应：

```json
{
  "lines": ["2026-01-01T00:00:00Z log line"],
  "nextSince": "2026-01-01T00:00:01Z"
}
```

- `tail` 限制 1-2000，默认 200。
- `since` 为空时只取 `tail`；不为空时从该时间继续读取。
- 前端自动跟随时每秒轮询，离开日志页或关闭弹窗后停止。

### 5.5 容器创建与重建

`POST /api/docker/container/create`

请求：

```json
{
  "name": "nginx",
  "image": "nginx:latest",
  "networkMode": "bridge",
  "restartPolicy": "unless-stopped",
  "ports": [{ "hostPort": 8080, "containerPort": 80, "protocol": "tcp" }],
  "volumes": [{ "hostPath": "/data/nginx", "containerPath": "/usr/share/nginx/html", "readOnly": false }],
  "env": [{ "key": "TZ", "value": "Asia/Shanghai" }]
}
```

响应：`{ "id": "..." }`

`POST /api/docker/container/recreate`

请求：`{ "id": "...", "pullImage": true }`

- 从已有容器读取配置、端口、挂载、环境变量、网络、重启策略。
- 可选先拉取镜像。
- 停止旧容器，将旧容器重命名为 `<name>-backup-<timestamp>`。
- 使用原名称创建并启动新容器。
- 成功后删除旧容器；失败时尽力恢复旧容器名称并删除新容器。

### 5.6 容器终端

WebSocket：

```text
GET /api/docker/container/exec?token=<cToken>&id=<containerId>&shell=/bin/sh&cols=120&rows=30
```

- 使用 WebSocket；`token` 为现有 `CUserToken`。
- 服务端校验 token 对应用户为管理员。
- 使用 Docker `ContainerExecCreate + ContainerExecAttach`，TTY 开启。
- 前端输入以文本消息发送；服务端输出以文本消息返回。
- 窗口尺寸变化时发送 `{ "type": "resize", "cols": 120, "rows": 30 }`。
- 连接关闭时关闭 Docker attach 连接。

### 5.7 容器文件

`POST /api/docker/container/files/list`

请求：`{ "id": "...", "path": "/" }`

响应：

```json
{
  "path": "/",
  "entries": [
    { "name": "etc", "path": "/etc", "type": "directory", "size": 4096, "mode": "drwxr-xr-x", "modified": "2026-01-01T00:00:00Z" }
  ]
}
```

`POST /api/docker/container/files/mkdir`

请求：`{ "id": "...", "path": "/data/new" }`

`POST /api/docker/container/files/rename`

请求：`{ "id": "...", "path": "/data/a", "newName": "b" }`

`POST /api/docker/container/files/delete`

请求：`{ "id": "...", "path": "/data/a", "recursive": true }`

`POST /api/docker/container/files/read`

请求：`{ "id": "...", "path": "/data/a.txt" }`

响应：`{ "name": "a.txt", "encoding": "base64", "content": "..." }`

- 文件上限 20 MiB。
- 前端可保存为本地文件。

`POST /api/docker/container/files/write`

请求：

```json
{
  "id": "...",
  "path": "/data",
  "name": "a.txt",
  "encoding": "base64",
  "content": "...",
  "overwrite": true
}
```

### 5.8 镜像与仓库

`POST /api/docker/image/getList`

响应项：

```json
{
  "id": "sha256:...",
  "repoTags": ["nginx:latest"],
  "repoDigests": ["nginx@sha256:..."],
  "size": 123456,
  "created": 1700000000,
  "containers": 1
}
```

`POST /api/docker/image/pull`

请求：`{ "reference": "nginx:latest" }`

`POST /api/docker/image/remove`

请求：`{ "id": "...", "force": false }`

`POST /api/docker/image/prune`

请求：`{ "danglingOnly": true }`

`POST /api/docker/image/checkUpdate`

请求：`{ "reference": "nginx:latest" }`

响应：`{ "currentDigest": "...", "remoteDigest": "...", "updateAvailable": true }`

`POST /api/docker/registry/login`

请求：

```json
{ "server": "registry.example.com", "username": "user", "password": "pass" }
```

仓库凭证保存在进程内缓存，不写入日志；后续拉取私有镜像时复用。

### 5.9 网络

- `POST /api/docker/network/getList`
- `POST /api/docker/network/create`：`{ name, driver?, subnet?, gateway? }`
- `POST /api/docker/network/remove`：`{ id }`
- `POST /api/docker/network/connect`：`{ id, containerId, aliases? }`
- `POST /api/docker/network/disconnect`：`{ id, containerId, force? }`

列表项包含：`id`、`name`、`driver`、`scope`、`internal`、`ipam`、`containers`。

### 5.10 卷

- `POST /api/docker/volume/getList`
- `POST /api/docker/volume/create`：`{ name, driver?, labels? }`
- `POST /api/docker/volume/remove`：`{ name, force? }`
- `POST /api/docker/volume/prune`

### 5.11 系统概览与清理

`POST /api/docker/system/info`

响应：

```json
{
  "version": "29.1.3",
  "apiVersion": "1.52",
  "os": "linux",
  "arch": "amd64",
  "cpus": 8,
  "memoryTotal": 17179869184,
  "containers": { "total": 10, "running": 6, "paused": 0, "stopped": 4 },
  "images": 15,
  "networks": 5,
  "volumes": 8,
  "diskUsage": {
    "images": { "total": 1, "active": 1, "size": 1, "reclaimable": 0 },
    "containers": { "total": 1, "active": 1, "size": 1, "reclaimable": 0 },
    "volumes": { "total": 1, "active": 1, "size": 1, "reclaimable": 0 },
    "buildCache": { "total": 0, "active": 0, "size": 0, "reclaimable": 0 }
  }
}
```

`POST /api/docker/system/prune`

请求：

```json
{ "containers": true, "images": true, "networks": true, "volumes": false, "buildCache": true }
```

响应返回各资源清理的空间。

### 5.12 Compose 项目

`POST /api/docker/compose/getList`

从容器标签聚合：

- `com.docker.compose.project`
- `com.docker.compose.service`
- `com.docker.compose.project.working_dir`
- `com.docker.compose.project.config_files`

响应：

```json
{
  "list": [
    {
      "name": "media",
      "workingDir": "/opt/media",
      "configFiles": ["/opt/media/compose.yml"],
      "services": [
        { "name": "jellyfin", "containerId": "...", "state": "running", "status": "Up 2 hours", "image": "jellyfin/jellyfin" }
      ]
    }
  ]
}
```

`POST /api/docker/compose/action`

请求：`{ "name": "media", "action": "start|stop|restart" }`

对项目下所有容器执行操作，返回逐容器结果。

### 5.13 事件

`POST /api/docker/events/list`

请求：`{ "since": 0, "until": 0, "limit": 200 }`

响应：

```json
{
  "events": [
    { "time": 1700000000, "type": "container", "action": "die", "actorId": "...", "actorName": "nginx", "attributes": {} }
  ]
}
```

- 前端每 2 秒轮询。
- 对 `die`、`oom`、`health_status: unhealthy` 事件显示提示；管理员浏览器通知权限开启时可发送浏览器通知。

## 6. 前端类型与 API

新增或扩展：

- `src/typings/docker.d.ts`：容器、统计、详情、终端。
- `src/typings/dockerResources.d.ts`：镜像、网络、卷、系统、Compose、事件。
- `src/api/docker/container.ts`：容器列表、详情、日志、批量操作、创建、重建、终端 URL、文件操作。
- `src/api/docker/image.ts`
- `src/api/docker/network.ts`
- `src/api/docker/volume.ts`
- `src/api/docker/system.ts`
- `src/api/docker/compose.ts`
- `src/api/docker/events.ts`
- `src/api/docker/registry.ts`

所有接口通过现有 `post` 封装；文件下载使用 `fetch`/Blob；终端使用原生 WebSocket。

## 7. 页面实现要求

### 7.1 管理二级页签

`DockerManage/index.vue` 使用 `NTabs`：

- 概览
- 容器
- 镜像
- 网络
- 卷
- Compose
- 事件

页签状态保留；切换不丢失正在进行的筛选、日志或表单状态。

### 7.2 容器

- 顶部工具栏：搜索、状态筛选、项目筛选、刷新、自动刷新开关/间隔、批量操作。
- 表格支持多选。
- 名称列展示名称、镜像、Compose 项目、健康状态。
- 资源列展示 CPU、内存、网络 RX/TX、磁盘 I/O。
- 行操作菜单：详情、日志、终端、文件、启动/停止、重启、暂停/恢复、删除、添加到桌面。
- 详情抽屉中包含 4 个页签。
- 删除/重建必须二次确认。
- 创建容器与重建容器使用模态表单。

### 7.3 镜像

- 列表：Tag、ID、大小、创建时间、使用容器数。
- 操作：拉取、检查更新、删除、清理未使用镜像。
- 仓库登录入口。
- 删除/清理需要二次确认。

### 7.4 网络与卷

- 表格 + 创建/删除操作。
- 网络显示驱动、范围、子网、连接容器数。
- 卷显示驱动、挂载点、使用容器数。
- 删除/清理需要二次确认。

### 7.5 概览

- 卡片展示 Docker 版本、容器/镜像/网络/卷数量、磁盘占用。
- 系统清理按钮和清理结果。
- Docker 不可用时显示错误与解决方案链接。

### 7.6 Compose

- 项目卡片：名称、目录、配置文件、服务状态。
- 操作：启动、停止、重启项目。
- 展开服务后可以查看容器并跳到容器详情。

### 7.7 事件

- 时间、类型、动作、对象、属性。
- 支持按类型筛选、清空本地列表、暂停轮询。
- 异常事件高亮。

### 7.8 终端与文件

- 终端使用 `@xterm/xterm` + `@xterm/addon-fit`，只在打开终端页签时连接 WebSocket。
- 关闭抽屉/切换容器时主动断开 WebSocket。
- 文件管理器使用面包屑路径，支持新建目录、上传、下载、重命名、删除。

## 8. i18n

所有新增文案同时写入：

- `src/locales/zh-CN.json`
- `src/locales/en-US.json`

建议命名：

- `docker.manageTabs.*`
- `apps.dockerManage.*`
- `dockerImage.*`
- `dockerNetwork.*`
- `dockerVolume.*`
- `dockerCompose.*`
- `dockerEvents.*`
- `dockerSystem.*`

## 9. 验收标准

- `pnpm type-check` 通过。
- 前端 ESLint 通过。
- `pnpm build-only` 通过。
- Go 代码 `gofmt` 通过。
- `cd service && go build -o /tmp/sun-panel-spec-check main.go` 通过。
- 无 Docker 环境时页面显示错误而不会崩溃。
- Docker 正常时：
  - 管理二级页签均可打开。
  - 容器启停、重启、暂停、删除、批量操作可用。
  - 详情、日志、终端、文件可用。
  - 镜像、网络、卷、概览、Compose、事件页面可用。
  - 市场模块保持原有功能。
- 缩放系统应用弹窗时布局不溢出，左上角保持固定。

## 10. 实施拆分

### 10.1 后端

- 扩展 Docker SDK 封装。
- 新增 API 请求/响应结构。
- 新增容器、镜像、网络、卷、系统、Compose、事件、终端、文件处理器。
- 注册路由。
- 保持旧接口兼容。

### 10.2 前端容器管理

- 扩展 Docker 类型与容器 API。
- 重构容器表格、工具栏、批量操作、行操作。
- 增加详情、日志、创建、重建。
- 扩展资源统计展示。

### 10.3 前端资源与高级功能

- 管理二级页签。
- 概览、镜像、网络、卷、Compose、事件。
- 终端与文件管理页面。

### 10.4 集成

- 合并/补充 i18n。
- 检查接口字段与类型一致。
- 构建、浏览器验证、部署到运行目录。
