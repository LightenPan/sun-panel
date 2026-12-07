# Docker 应用市场（Docker Market）规格

> 状态：待实现
> 适用范围：当前开源代码库
> 相关代码：`service/lib/docker/`、`service/api/api_v1/docker/`、`service/router/docker/`、`src/components/apps/DockerManage/`

## 1. 目标

在 Sun-Panel 中增加一个管理员专用的 Docker 应用市场：

- 分类和应用数据直接来自 Docker Hub 公开 API。
- 可以搜索、查看应用信息（描述、star、pull、官方标记、分类）。
- 可以选择镜像 tag，拉取镜像并读取镜像暴露的端口/卷/环境变量。
- 配置容器名称、端口映射、卷、环境变量、重启策略后安装并启动容器。
- 管理已安装的市场容器：列表、启动、停止、删除。
- 不依赖外部数据库，使用现有 Docker socket 和 Sun-Panel 配置。

## 2. 非目标

- 不实现 docker compose / 多容器编排。
- 不实现镜像升级、回滚、镜像清理。
- 不实现容器日志查看、终端、exec（后续可加）。
- 不实现自动端口分配以外的网络高级配置（仅 bridge/host）。
- 不实现非管理员访问；市场所有接口仅管理员可用。
- 不实现 Docker Hub 登录/私有镜像；仅公开镜像。
- 不实现完整的 Hub 分类页爬虫；分类应用通过 Hub 搜索 + 仓库详情中的 `categories` 过滤。

## 3. Docker Hub 数据源

### 3.1 分类

`GET https://hub.docker.com/v2/categories/`

响应：

```json
[
  { "name": "Networking", "slug": "networking" },
  { "name": "Security", "slug": "security" }
]
```

### 3.2 搜索

`GET https://hub.docker.com/v2/search/repositories/?query={query}&page={page}&page_size={size}`

响应：

```json
{
  "count": 297365,
  "next": "...",
  "results": [
    {
      "repo_name": "nginx",
      "short_description": "Official build of Nginx.",
      "star_count": 21444,
      "pull_count": 13685161782,
      "repo_owner": "",
      "is_automated": false,
      "is_official": true
    }
  ]
}
```

- `query=*` 可作为热门/全部。
- `page_size` 最大 50。

### 3.3 仓库详情

`GET https://hub.docker.com/v2/repositories/{namespace}/{repo}/`

- 官方镜像（`repo_name` 不含 `/`）使用 `library/{repo}`。
- 响应包含 `description`、`full_description`、`star_count`、`pull_count`、`categories`（`[{name,slug}]`）、`logo_url`（可能为空）。

### 3.4 标签

`GET https://hub.docker.com/v2/repositories/{namespace}/{repo}/tags/?page_size=50`

响应 `results[].name`。默认选择 `latest`（如果存在）。

### 3.5 分类过滤

Docker Hub 公开搜索 API 不支持 `category` 过滤参数（传了也会被忽略）。因此：

- 选择分类时，以分类名称作为搜索 query 拉取一页结果。
- 对结果逐个获取仓库详情（最多当前页 24 个，使用缓存），保留 `categories[].slug` 包含当前分类 slug 的项。
- 若过滤后为空，返回该分类名称搜索的原始结果作为兜底，并在响应中标记 `filtered: false`。
- 前端展示时不需要区分，正常显示应用卡片。

### 3.6 缓存与请求

- 新增 `service/lib/dockerHub` 包。
- HTTP 客户端超时 15s，`User-Agent: Sun-Panel`。
- 内存缓存（`global.NewCache` 或包内 TTL map）：
  - 分类 10 分钟
  - 搜索 5 分钟
  - 仓库详情 10 分钟
  - 标签 10 分钟
- 非 200 返回错误，错误信息包含状态码和 Hub 返回片段。
- 详情请求并发限制为 5。

## 4. 后端 API

所有接口前缀 `/api/docker/market`，使用 `middleware.LoginInterceptor + middleware.AdminInterceptor`。

### 4.1 分类

`POST /api/docker/market/categories`

响应：`{code:0,data:{list:[{name,slug}]}}`（`SuccessListData`）。

### 4.2 搜索

`POST /api/docker/market/search`

请求：

```json
{ "query": "nginx", "category": "web-servers", "page": 1, "pageSize": 24 }
```

- `query` 和 `category` 至少一个；都为空时 `query="*"`。
- `pageSize` 限制 1-50，默认 24。
- `category` 为 slug；后端需要分类名称（从分类缓存中查）作为搜索 query。

响应：

```json
{
  "code": 0,
  "data": {
    "list": [
      {
        "repo": "nginx",
        "name": "nginx",
        "description": "Official build of Nginx.",
        "stars": 21444,
        "pulls": 13685161782,
        "official": true,
        "categories": [{"name":"Web servers","slug":"web-servers"}],
        "logoUrl": ""
      }
    ],
    "count": 100,
    "page": 1,
    "hasMore": true,
    "filtered": true
  }
}
```

### 4.3 详情/标签

`POST /api/docker/market/detail`

请求：`{ "repo": "nginx" }`

响应：

```json
{
  "code": 0,
  "data": {
    "repo": "nginx",
    "description": "...",
    "fullDescription": "...",
    "stars": 21444,
    "pulls": 13685161782,
    "official": true,
    "categories": [...],
    "logoUrl": "",
    "tags": ["latest", "alpine", "..."]
  }
}
```

### 4.4 准备镜像（拉取 + 解析）

`POST /api/docker/market/prepare`

请求：`{ "repo": "nginx", "tag": "latest" }`

响应：`{ "code": 0, "data": { "jobId": "uuid" } }`

异步任务：

1. `ImagePull` 拉取镜像，读取并消费 pull 流；更新任务进度/消息。
2. `ImageInspectWithRaw` 读取镜像配置。
3. 任务结果：

```json
{
  "image": "nginx:latest",
  "exposedPorts": ["80/tcp"],
  "volumes": ["/usr/share/nginx/html"],
  "env": ["PATH=...", "NGINX_VERSION=..."],
  "entrypoint": ["/docker-entrypoint.sh"],
  "cmd": ["nginx", "-g", "daemon off;"]
}
```

### 4.5 安装

`POST /api/docker/market/install`

请求：

```json
{
  "repo": "nginx",
  "tag": "latest",
  "name": "nginx",
  "networkMode": "bridge",
  "restartPolicy": "unless-stopped",
  "ports": [
    { "hostPort": 18080, "containerPort": 80, "protocol": "tcp" }
  ],
  "volumes": [
    { "hostPath": "/data/nginx/html", "containerPath": "/usr/share/nginx/html", "readOnly": false }
  ],
  "env": [
    { "key": "TZ", "value": "Asia/Shanghai" }
  ]
}
```

响应：`{ "code": 0, "data": { "jobId": "uuid" } }`

异步任务：

1. 确保镜像存在（不存在则拉取）。
2. `ContainerCreate`：
   - `Image`: `repo:tag`
   - `Env`: `KEY=VALUE`
   - `ExposedPorts`: `nat.PortSet`
   - `HostConfig.PortBindings`: `nat.PortMap`；`hostPort` 为空时使用 Docker 自动分配。
   - `HostConfig.Binds`: `hostPath:containerPath[:ro]`
   - `HostConfig.RestartPolicy`: 默认 `unless-stopped`
   - `HostConfig.NetworkMode`: `bridge`（默认）或 `host`
   - `Labels`: `sun-panel.market=1`、`sun-panel.market.repo`、`sun-panel.market.tag`
3. `ContainerStart`。
4. 任务结果：`{ "containerId": "...", "name": "..." }`。

### 4.6 任务状态

`POST /api/docker/market/jobStatus`

请求：`{ "jobId": "uuid" }`

响应：

```json
{
  "code": 0,
  "data": {
    "status": "pending|pulling|inspecting|creating|starting|done|error",
    "message": "Pulling from library/nginx",
    "progress": 42,
    "result": {}
  }
}
```

- 任务存放在缓存中，TTL 2 小时。
- 前端每 1 秒轮询。
- 任务失败时 `status=error`，`message` 为可读错误。

### 4.7 已安装列表

`POST /api/docker/market/installed`

- 使用 `ContainerList` + label 过滤 `sun-panel.market=1`，`All=true`。
- 响应：

```json
{
  "list": [
    {
      "id": "...",
      "name": "nginx",
      "image": "nginx:latest",
      "state": "running",
      "status": "Up 2 minutes",
      "created": 1700000000,
      "ports": [{ "ip": "0.0.0.0", "publicPort": 18080, "privatePort": 80, "type": "tcp" }]
    }
  ],
  "count": 1
}
```

### 4.8 启动/停止/删除

- `POST /api/docker/market/start` `{ "id": "..." }`
- `POST /api/docker/market/stop` `{ "id": "..." }`
- `POST /api/docker/market/remove` `{ "id": "...", "force": true }`

实现前先 `ContainerInspect` 校验容器带有 `sun-panel.market=1` label，否则拒绝。

- start: `ContainerStart`
- stop: `ContainerStop`（timeout 10s）
- remove: `ContainerRemove`（`Force` 默认 true）；不删除镜像、不删除卷。

### 4.9 校验与安全

- 管理员接口，禁止非管理员。
- `repo`：`^[a-zA-Z0-9][a-zA-Z0-9._/-]*$`，长度 ≤ 200；不允许 `..`、空格、shell 字符。
- `tag`：`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`。
- 容器名：`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,62}$`；为空时从 repo 生成；重复时报错。
- 端口：1-65535；protocol `tcp|udp`；hostPort 可为空（自动分配）。
- 卷：hostPath/containerPath 必须绝对路径，且不含 `..`；readOnly 可选。
- env key：`^[A-Za-z_][A-Za-z0-9_]*$`；value 长度 ≤ 4096。
- networkMode 仅 `bridge|host`；host 模式下忽略端口映射并提示。
- 不使用 privileged、cap-add、host PID、host IPC。
- 所有 Docker 操作使用 Docker SDK，不拼接 shell 命令。
- 安装/删除属于高风险操作，前端显示管理员警告。

## 5. 前端

### 5.1 应用注册

新增内置应用 `DockerMarket`：

- 文件：`src/components/apps/DockerMarket/index.vue`
- `src/utils/cmn/builtInApps.ts` 增加：
  ```ts
  {
    name: t('apps.dockerMarket.appName'),
    componentName: 'DockerMarket',
    icon: 'tabler-brand-docker',
    roles: [1],
  }
  ```
- `src/components/apps/index.ts` 增加导出（可选）。

### 5.2 市场页

- 顶部：搜索框 + 刷新按钮。
- 左侧分类列表：`全部/热门` + Hub 分类；点击切换分类。
- 应用卡片网格：
  - 名称、描述（截断）、官方 tag、star/pull、分类 tag。
  - “安装”按钮。
- 分页/加载更多；每页 24。
- 加载/空/错误状态。

### 5.3 安装弹窗

- 打开时请求 detail + tags。
- 字段：
  - 镜像 tag 下拉（默认 latest）。
  - “准备镜像”按钮：调用 prepare，轮询 jobStatus；显示进度/消息；完成后展示镜像配置。
  - 容器名称（默认 repo slug）。
  - 网络模式（bridge/host）。
  - 重启策略（unless-stopped/always/on-failure/no）。
  - 端口映射表：预填 `exposedPorts`（containerPort/protocol），hostPort 可编辑/留空自动分配；支持添加/删除。
  - 卷表：预填镜像 `volumes` 的容器路径，hostPath 可编辑；支持添加/删除/只读。
  - 环境变量表：预填镜像 `env`（可编辑/删除/添加）。
  - 安装按钮：调用 install，轮询 jobStatus；成功后关闭并刷新已安装列表。
- 警告：镜像来自 Docker Hub，请确认来源；安装会创建并启动容器；卷路径/端口由管理员确认。

### 5.4 已安装页

- 表格/卡片：名称、镜像、状态、端口、创建时间、操作。
- 操作：启动、停止、删除（二次确认）、打开（`http://<当前主机>:<publicPort>`）。
- 刷新按钮。
- 空状态提示。

### 5.5 API 模块/类型/i18n

- `src/api/docker/market.ts`。
- `src/typings/dockerMarket.d.ts`（或扩展 `docker.d.ts`）。
- 中英文 i18n：`apps.dockerMarket.*`、`dockerMarket.*`。

## 6. 文件清单

后端新增：

- `service/lib/dockerHub/hub.go`
- `service/biz/dockerMarket.go`
- `service/api/api_v1/docker/market.go`
- `service/api/api_v1/common/apiData/dockerApiStructs/market.go`
- `service/router/docker/market.go`

后端修改：

- `service/router/docker/A_ENTER.go`（注册市场路由）
- `service/api/api_v1/docker/A_ENTER.go`（新增 Market API）
- `service/lib/docker/docker.go`（如缺少 pull stream / create / start / remove 辅助方法则补充）
- `service/biz/A_ENTER.go`（如需要新增 `DockerMarket` 单例）
- `service/router/docker/container.go`（可选复用）

前端新增：

- `src/api/docker/market.ts`
- `src/typings/dockerMarket.d.ts`
- `src/components/apps/DockerMarket/index.vue`

前端修改：

- `src/utils/cmn/builtInApps.ts`
- `src/components/apps/index.ts`
- `src/locales/zh-CN.json`
- `src/locales/en-US.json`

## 7. 验收标准

- `POST /api/docker/market/categories` 返回 Hub 分类（16 个左右）。
- `POST /api/docker/market/search` 搜索 `nginx` 返回结果；选择分类返回带分类匹配的应用。
- `POST /api/docker/market/detail` 返回描述、stars、pulls、categories、tags。
- prepare `nginx:alpine`：
  - 拉取成功；
  - 返回 exposedPorts 包含 `80/tcp`；
  - 返回镜像 env/volumes（如有）。
- install `nginx:alpine`：
  - 使用 hostPort 18080 -> 80 创建并启动容器；
  - `curl http://127.0.0.1:18080/` 返回 nginx 页面；
  - `installed` 列表出现该容器（label `sun-panel.market=1`）；
  - stop/start/remove 正常；
  - 删除测试容器，必要时删除测试镜像。
- 非管理员调用市场接口返回 1005。
- 重复容器名、非法端口、非法 repo/tag 返回错误。
- 前端 `pnpm type-check`、ESLint、`pnpm build-only` 通过。
- 主站、子路由、现有 Docker 管理不受影响。

## 8. 限制

- Docker Hub 公开搜索 API 不支持 category 参数，分类应用通过搜索 + 详情 `categories` 过滤，可能少于 Hub 分类页的完整列表。
- Hub 可能限流/Cloudflare 拦截；后端需要缓存和友好错误。
- 拉取大镜像可能耗时；使用异步任务和轮询。
- 安装容器不自动配置应用所需的环境变量/卷，用户需按应用文档填写。
- 不自动更新镜像，不自动删除数据卷。
