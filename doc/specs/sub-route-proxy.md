# 子路由反向代理（Sub-route Proxy）规格

> 状态：待实现
> 适用范围：当前开源代码库
> 相关代码：`service/router/A_ENTER.go`、`service/lib/cmn/systemSetting/`、`src/components/apps/`

## 1. 背景与目标

Sun-Panel 目前只能通过卡片链接到外部地址（当前页 / 新窗口 / iframe 浮层），不能把同源下的路径代理到另一个服务。本次增加“子路由”能力：

- 管理员在面板中配置 `path -> target` 映射。
- 浏览器访问 `/app/{path}/...` 时，由 Go 后端反向代理到 `target`。
- 例如：`/app/romm/` -> `http://romm:8080`。

## 2. 非目标

- 不实现 HTML / CSS / JS 内容改写。目标应用必须自己支持子路径部署（base path），否则请使用子域名。
- 不实现按用户 / 角色的访问控制。子路由默认不经过 Sun-Panel 登录校验（见第 6.6 节）。
- 不实现 TCP / UDP 代理、子域名路由、多级嵌套 path。
- 不引入 PRO 授权限制。

## 3. 术语

- **子路由（sub-route）**：`/app/{path}` 前缀到目标 URL 的映射。
- **path**：子路由 slug，例如 `romm`。
- **target**：目标服务基地址，例如 `http://romm:8080` 或 `http://127.0.0.1:8080/base`。

## 4. 配置模型

### 4.1 存储

不新增数据库表。复用现有 `SystemSetting` 键值存储：

- key：`sub_routes`
- value：JSON 数组，元素为下面的 `SubRoute`。

在 `service/lib/cmn/systemSetting/systemSetting.go` 增加常量：

```go
SUB_ROUTES = "sub_routes"
```

读写统一走 `global.SystemSetting.GetValueByInterface` / `Set`，自动使用现有缓存并在保存后失效。

### 4.2 数据结构

```json
{
  "id": "uuid",
  "name": "Romm",
  "path": "romm",
  "target": "http://romm:8080",
  "stripPrefix": false,
  "enabled": true,
  "sort": 0
}
```

字段说明：

- `id`：string，UUID；保存时为空则由后端生成。
- `name`：显示名称，1-50 字符，必填。
- `path`：小写 slug，1-32 字符，正则 `^[a-z0-9][a-z0-9_-]*$`，全局唯一。
- `target`：绝对 `http://` 或 `https://` URL，必须有 host；允许 query（例如 `?token=...`）和 base path；不允许 fragment。
- `stripPrefix`：转发时是否去掉 `/app/{path}` 前缀。
- `enabled`：是否启用。
- `sort`：排序，升序。

### 4.3 校验规则

后端保存时统一校验并规范化：

- `name = strings.TrimSpace(name)`，为空返回错误。
- `path = strings.ToLower(strings.TrimSpace(path))`，不匹配正则返回错误，重复返回错误。
- `target = strings.TrimSpace(target)`，去掉末尾 `/`；`url.Parse` 失败、scheme 不是 http / https、host 为空、RawQuery / Fragment 非空返回错误。
- `id` 为空或重复时生成新的 UUID。
- 按 `sort` 升序排序后保存。
- 错误通过 `apiReturn.Error(c, err.Error())` 返回，前端直接展示 `msg`。

## 5. 后端 API

所有管理 API 都要求管理员：`middleware.LoginInterceptor, middleware.AdminInterceptor`。

### 5.1 获取列表

`POST /api/panel/subRoute/getList`

响应：

```json
{ "code": 0, "msg": "OK", "data": { "list": [ ... ], "count": 1 } }
```

使用 `apiReturn.SuccessListData(c, list, int64(len(list)))`。

### 5.2 保存列表

`POST /api/panel/subRoute/saveList`

请求：

```json
{ "list": [ { ...SubRoute } ] }
```

响应：`{ "code": 0, "msg": "OK" }`。

实现为整表覆盖保存（MVP 不做逐条 CRUD）。

## 6. 代理路由

### 6.1 注册

在 `service/router/A_ENTER.go` 的 `InitRouter` 中、`bindWebRouters` 之前注册：

```go
router.Any("/app/*subPath", subRouteProxyHandler)
```

同时把 `"app"` 加入 `bindWebRouters` 的 `skipDirs`，避免 `web/app` 目录与代理路由冲突。

### 6.2 匹配

- `c.Param("subPath")` 形如 `/romm/foo` 或 `/romm`。
- 取第一段作为 slug；按 slug 查找 `enabled == true` 的子路由。
- 找不到：返回 HTTP 404，纯文本 `sub-route not found`。
- 访问 `/app/{slug}`（无末尾斜杠）：返回 308 重定向到 `/app/{slug}/`，保证相对路径正确。
- 拒绝包含 `..` 路径段的请求（HTTP 400）。
- 只允许 `GET/POST/PUT/PATCH/DELETE/HEAD/OPTIONS` 等常规方法；`router.Any` 已覆盖。

### 6.3 路径转发

使用 `net/http/httputil.ReverseProxy`（`NewSingleHostReverseProxy` 或自定义 Director）。

- `stripPrefix == false`：
  - 目标收到 `target.Path + /app/{slug}/...`
  - 适用于目标应用已配置 base path `/app/{slug}` 的情况。
- `stripPrefix == true`：
  - 目标收到 `target.Path + /...`（去掉 `/app/{slug}`）。
  - 仅适用于目标应用所有资源都使用相对路径的情况；绝对路径资源会 404。
- 保留 query string。
- target 自带的 query（如 `?token=...`）会合并到每个转发请求，请求自身的 query 优先。
- 保留原始 method / body / headers。
- 设置：
  - `req.Host = target.Host`
  - `X-Forwarded-Host`（原始 Host，若未设置）
  - `X-Forwarded-Proto`（原始协议，若未设置）
  - `X-Forwarded-Prefix: /app/{slug}`
  - 非本机目标由 `ReverseProxy` 自动追加 `X-Forwarded-For`；本机目标（loopback / localhost）省略该头，避免本地网关将其识别为外部代理请求并要求 API key。
- `FlushInterval = -1`，支持 SSE / 流式响应；`httputil.ReverseProxy` 原生支持 WebSocket upgrade。

### 6.4 响应改写

`ModifyResponse` 中：

- 改写 `Location`：
  - 以 `/` 开头且尚未以 `/app/{slug}` 开头的相对地址，加上 `/app/{slug}` 前缀。
  - 指向 target 同 host 的绝对地址，转换为 `/app/{slug}{path}`。
  - 其他外站地址保持不变。
- 改写 `Set-Cookie`：
  - `Path` 为空或 `/` 时改为 `/app/{slug}/`。
  - `Domain` 等于 target hostname 时清空。
  - 使用 `resp.Cookies()` 解析并重新写回；若解析失败则跳过。
- 不修改 HTML / CSS / JS 内容。

### 6.5 错误处理

- target 不可达 / 代理错误：记录 `global.Logger.Errorln`，返回 HTTP 502，纯文本 `sub-route target unavailable`。
- 不把内部错误细节返回给浏览器。

### 6.6 安全说明

- 子路由代理不经过 `LoginInterceptor`：浏览器的 iframe / 子资源请求不会携带 Sun-Panel 的自定义 `token` header。管理界面必须明确提示“子路由是公开访问的，请依赖目标应用自身认证或网络隔离”。
- 只允许 http / https target，防止 `file://` 等 scheme。
- 管理 API 仅管理员可调用。
- target 由管理员配置，属于可信输入；但仍需校验 URL。

## 7. 前端

### 7.1 管理界面

新增内置应用 `SubRoute`：

- 文件：`src/components/apps/SubRoute/index.vue`
- 在 `src/utils/cmn/builtInApps.ts` 的 `systemApps` 增加：

```ts
{
  name: t('apps.subRoute.appName'),
  componentName: 'SubRoute',
  icon: 'tabler-api', // 复用现有本地 SVG
  roles: [1],
}
```

- `AppLoader` 会按目录名动态加载，无需额外注册；可选在 `src/components/apps/index.ts` 增加导出。

界面要求：

- `NCard` + `NDataTable` 列出：名称、路径（显示 `/app/{path}/`）、目标地址、是否去掉前缀、启用、排序、操作。
- 顶部“添加”按钮；每行“编辑 / 删除 / 打开 / 添加到桌面”操作。
- “添加到桌面”弹窗选择桌面分组、卡片标题，创建指向 `/app/{path}/` 或子域名地址的普通卡片，图标使用 `/api/openness/subRoute/icon?path={path}`；同分组内已有相同 URL 时禁止重复添加。
- 添加 / 编辑使用 `NModal` + `NForm`，字段与数据结构一致。
- 保存策略：整表保存（调用 `saveList`），成功后重新拉取列表。
- 删除需 `useDialog` 二次确认。
- 使用 `useMessage` 提示成功 / 失败。
- 顶部 `NAlert` 显示三条提示：公开访问、目标应用需支持子路径、target 由服务端访问（Docker 内 127.0.0.1 不是宿主机）。
- 所有文案走 i18n。

### 7.2 API 模块

`src/api/panel/subRoute.ts`：

```ts
import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({ url: '/panel/subRoute/getList' })
}

export function saveList<T>(list: SubRoute.Info[]) {
  return post<T>({ url: '/panel/subRoute/saveList', data: { list } })
}
```

### 7.3 类型

`src/typings/subRoute.d.ts`：

```ts
declare namespace SubRoute {
  interface Info {
    id: string
    name: string
    path: string
    target: string
    stripPrefix: boolean
    enabled: boolean
    sort: number
  }
}
```

### 7.4 i18n

在 `src/locales/zh-CN.json` 和 `en-US.json` 增加：

- `apps.subRoute.appName`
- `subRoute.*`（标题、字段、提示、校验、成功 / 失败等）

## 8. 文件清单

后端新增：

- `service/biz/subRoute.go`
- `service/api/api_v1/common/apiData/panelApiStructs/subRoute.go`
- `service/api/api_v1/panel/subRoute.go`
- `service/router/panel/subRoute.go`
- `service/router/subRouteProxy.go`
- `service/router/subdomainProxy.go`

后端修改：

- `service/lib/cmn/systemSetting/systemSetting.go`（新增 `SUB_ROUTES` 常量）
- `service/biz/A_ENTER.go`（新增 `SubRoute = SubRouteType{}`）
- `service/api/api_v1/panel/A_ENTER.go`（新增 `SubRouteApi SubRouteApi`）
- `service/router/panel/A_ENTER.go`（调用 `InitSubRoute`）
- `service/router/A_ENTER.go`（注册代理路由与子域名中间件；`skipDirs` 增加 `app`）

前端新增：

- `src/api/panel/subRoute.ts`
- `src/typings/subRoute.d.ts`
- `src/components/apps/SubRoute/index.vue`
- `src/components/apps/SubRoute/DockerImport.vue`
- `src/utils/cmn/subRoute.ts`

前端修改：

- `src/components/apps/SubRoute/index.vue`（增加“从 Docker 导入”入口、导入结果合并、桌面卡片创建与刷新）
- `src/utils/cmn/builtInApps.ts`
- `src/components/apps/index.ts`（可选）
- `src/locales/zh-CN.json`
- `src/locales/en-US.json`

## 9. 验收标准

- `cd service && gofmt -w ... && go build -o /tmp/sun-panel --ldflags="-X sun-panel/global.RUNCODE=release" main.go` 通过（需先生成 `service/assets/bindata.go`）。
- `pnpm type-check` 通过。
- `pnpm lint`（或对改动文件执行 eslint）通过。
- 手工验证：
  1. 启动一个 mock 目标服务（如 `python3 -m http.server 9000`）。
  2. 启动 Sun-Panel，登录管理员，打开“子路由”应用，添加 `path=test`、`target=http://127.0.0.1:9000`、`stripPrefix=true`。
  3. `curl -i http://127.0.0.1:3002/app/test/` 返回 mock 服务内容。
  4. `curl -i http://127.0.0.1:3002/app/test` 返回 308 到 `/app/test/`。
  5. 未配置的 `/app/unknown/` 返回 404。
  6. 重启后端后配置仍在。
  7. Docker 导入：`POST /api/docker/container/getList` 返回容器列表；勾选有已发布 TCP 端口的容器后，能生成对应子路由（target 形如 `http://127.0.0.1:{publicPort}`），无端口容器不可勾选，重复 path 自动追加后缀。
  8. Docker 导入勾选“同时添加到桌面”后，首页对应分组出现指向 `/app/{path}/` 的卡片。
  9. 无已发布端口的 host 网络容器（如 magpie）可手动填写 `http://127.0.0.1:<port>` 后导入，并生成对应子路由/桌面卡片。
  10. `GET /api/openness/subRoute/icon?path={path}` 返回目标 favicon；目标不可达或没有 favicon 时 302 到 `/favicon.ico`。
  11. 子路由页“同步桌面图标”将匹配卡片的图标更新为该接口地址，刷新桌面后显示目标图标。
- 不破坏现有 `/api`、`/uploads`、`/custom`、SPA fallback。

## 10. Docker 服务导入（新增）

### 10.1 目标

在“子路由”管理应用中增加“从 Docker 导入”入口，列出本机 Docker 容器，允许管理员勾选需要暴露的服务，自动生成子路由配置；可选同时为导入的服务创建桌面卡片。

### 10.2 数据来源

复用现有管理员接口：

`POST /api/docker/container/getList`

响应为 `Common.ListResponse<Docker.Container.Info[]>`，每个容器包含 `name`、`image`、`state`、`ports`（`ip`、`privatePort`、`publicPort`、`type`），以及 `networkMode`、`command`（用于 host 网络容器的端口识别）。

不新增后端接口；导入映射在前端完成，最终调用现有 `saveList` 整表保存。

桌面卡片复用现有接口 `POST /api/panel/itemIcon/addMultiple`；分组列表复用 `POST /api/panel/itemIconGroup/getList`，分组内卡片复用 `POST /api/panel/itemIcon/getListByGroupId`。

### 10.3 映射规则

对每个勾选的容器：

- 只考虑 `type == "tcp"` 且 `publicPort > 0` 的端口。
- 若没有已发布 TCP 端口（常见于 host 网络容器）：
  - 显示“host 网络”或“未发布 TCP 端口”标签和手动目标输入框。
  - 尝试从容器 `command` 解析显式端口（如 `--addr 0.0.0.0:3430` → `3430`），并自动填入 `http://127.0.0.1:3430`；识别不到时手动填写。
  - 输入有效的 `http://` / `https://` 地址后即可勾选。
- 若有多个端口：默认选择第一个“常见 Web 端口”（80、8080、3000、8000、5000、8888、9000、4000），否则选第一个；行内提供端口下拉选择。
- target host：
  - `ip` 为空、`0.0.0.0`、`::` → `127.0.0.1`
  - 其他 `ip` 原样使用
- target = `http://{host}:{publicPort}`。
- path = 容器名转小写 slug：
  - 非 `[a-z0-9_-]` 字符替换为 `-`
  - 去掉首尾 `-`
  - 截断到 32 字符
  - 为空则用 `docker`
  - 与现有子路由 path 及本次导入的其他 path 冲突时，追加 `-2`、`-3` ...
- name = 容器名。
- stripPrefix = false。
- enabled = true。
- sort = 当前列表最大 sort + 导入序号 + 1。

导入后仍可在子路由列表中编辑 path、target、stripPrefix、enabled、sort。

### 10.3.1 桌面卡片（可选）

导入弹窗默认勾选“同时添加到桌面”，并选择一个桌面分组。对每个导入的服务创建普通卡片：

- title = 容器名（截断到 50 字符）
- url = `/app/{path}/`
- icon = `{ itemType: 2, src: "/api/openness/subRoute/icon?path={path}" }`
- cardType = 1（普通卡片）
- openMethod = 2（新窗口）
- itemIconGroupId = 所选分组
- onlyName = path（与分组内已有 onlyName 冲突时追加 `-2`、`-3`）
- sort = 分组内最大 sort + 导入序号 + 1
- description = 容器镜像
- backgroundColor = 默认卡片背景色
- expandParam = `{}`

导入成功后调用 `useTriggerUpdateItemData().triggerUpdate()` 刷新桌面。

### 10.3.2 子路由图标

- 公开接口：`GET /api/openness/subRoute/icon?path={path}`，仅接受已启用的子路由 `path`，不接收任意 URL。
- 后端请求目标页面，解析首个 `<link rel="...icon...">`；相对地址按目标路径目录解析。找不到或下载失败时，依次尝试 `{targetPath}/favicon.ico` 和 `/favicon.ico`。
- 仅接受 `image/*` 响应，单文件上限 1 MiB；按 `route.id + target` 缓存 10 分钟，响应 `Cache-Control: public, max-age=300`。
- 失败时 302 到 Sun-Panel 自身 `/favicon.ico`，保证卡片图片不出现破图。
- `POST /api/panel/subRoute/syncIcons`（管理员）按 path 模式匹配 `only_name` 或 `url=/app/{path}/` 的当前用户卡片，子域名模式匹配 `only_name`，将 `icon_json` 更新为上述稳定地址。
- 子路由页提供“同步桌面图标”按钮，用于更新已有卡片；Docker 导入的新卡片直接使用该地址。

### 10.4 UI

- 在 `src/components/apps/SubRoute/index.vue` 顶部“添加”按钮旁增加“从 Docker 导入”按钮。
- 在“从 Docker 导入”按钮旁增加“同步桌面图标”按钮。
- 新建 `src/components/apps/SubRoute/DockerImport.vue`（`NModal`）：
  - 打开时请求 Docker 容器列表。
  - 表格列：勾选、容器名、状态、镜像、端口/目标预览、路径预览。
  - 无已发布端口的容器显示手动目标输入框；host 网络容器会尝试从 `command` 解析端口并自动填入；未填写/无效时导入按钮禁用（复选框仍可勾选）。
  - 已导入的容器（按 `name`/`path`/`target` 匹配）显示“已导入”并禁用复选框，避免重复导入。
  - 底部显示已选数量、取消、导入按钮。
  - 加载失败显示错误和重试按钮。
  - 空列表显示“没有发现 Docker 容器”。
  - 增加“同时添加到桌面”复选框和桌面分组下拉框（分组来自 `getList`，默认第一个分组）。
  - 分组为空或加载失败时禁用桌面选项并提示；仍可只导入子路由。
  - 提示：
    - 仅显示已发布 TCP 端口的容器；未发布端口的服务无法从宿主机直接访问。
    - 导入后可在列表中编辑。
    - 目标应用需支持子路径部署，否则静态资源可能 404。
- 确认导入后，父组件合并新条目，调用 `saveList` 保存子路由；若勾选桌面，再调用 `addMultiple` 创建卡片并刷新桌面；提示成功数量。

### 10.5 非目标

- 不启动 / 停止容器。
- 不保证识别 host 网络服务的实际监听端口；仅从容器 `command` 解析显式端口，识别不到时由用户手动填写目标地址。
- 不自动改写目标应用的 HTML / CSS / JS 路径。
- 不为已存在的子路由自动补桌面卡片；可在列表行操作中手动“添加到桌面”。

## 11. 限制与后续

- 子域名模式（第 12 节）是最稳的通用方案：应用运行在独立主机名根路径，无需路径改写。
- 路径模式可通过第 13 节的 sub_filter 规则改写响应内容；通用生成器提供保守的资源/API 规则，路由路径交给应用 router base；部分应用（如 Romm 的 `BASE_URL`）仍需自定义规则。
- Romm/SearXNG 也可继续使用 `14003`/`14004` sidecar 作为路径模式兜底；子域名模式可直连 `40002`/`8080`。
- 子路由默认公开；后续可增加 cookie / token 认证模式。
- Docker 导入目前仅支持已发布 TCP 端口或手动填写目标的容器；后续可增加自动识别 host 网络实际监听端口、自动创建面板卡片。
- 后续可增加逐条 CRUD、导入导出。

## 12. 子域名模式（subdomain）

### 12.1 目标

为每个子路由应用分配独立子域名，通过 Host 匹配把根路径请求原样转发到目标应用，避免路径前缀带来的绝对路径、Cookie、SPA router 问题。

```text
http://romm.example.com:3002/  ->  http://127.0.0.1:40002/
```

### 12.2 配置

`SubRoute` 增加字段：

```json
{
  "mode": "subdomain",
  "host": "romm.example.com",
  "path": "romm",
  "target": "http://127.0.0.1:40002"
}
```

- `mode`：`path`（默认，`/app/{path}/`）或 `subdomain`。
- `host`：子域名模式必填，完整主机名，不含 scheme/port/path；小写；唯一；不能是 `localhost` 或裸 IP。
- `path`：两种模式都必填，作为唯一标识（路径模式用于 URL，子域名模式用于卡片/样式标识）。
- `stripPrefix` 仅路径模式生效；子域名模式忽略。

### 12.3 路由与代理

- 在 Gin 全局中间件中按 `Host`（去端口、小写）匹配启用的子域名路由；匹配后在普通路由之前转发并 `Abort`。
- 根路径原样转发：`target.Path + req.URL.Path`，不做前缀剥离、不做内容改写。
- `req.Host` 保持公开子域名 Host（含端口），目标应用生成绝对 URL 时使用该 Host。
- 设置 `X-Forwarded-Host`、`X-Forwarded-Proto`；本机目标省略 `X-Forwarded-For`。
- `Location`：指向目标内部 host 的绝对地址转为相对地址；其他保持。
- `Set-Cookie`：保持 `Path`；仅清除指向目标内部 host 的 `Domain`。
- `FlushInterval=-1`，支持 WebSocket/SSE。
- 主站 Host 不匹配任何子域名路由时继续走原有 Sun-Panel 路由/SPA fallback。

### 12.4 前置条件

- DNS：`*.example.com` 或每条子域名记录指向 Sun-Panel 主机；局域网可用 `nip.io`/`sslip.io`（如 `romm.192.168.3.218.nip.io`）、本地 DNS 或 hosts。
- 端口：所有子域名必须访问同一个入口端口；Sun-Panel 在 3002 时 URL 带 `:3002`，或在前面放 Caddy/Traefik/nginx 监听 80/443。
- HTTPS：需要通配证书；或由外部代理终止 TLS。

### 12.5 UI

- 子路由表单增加“模式”选择（路径/子域名）和“子域名”输入；子域名模式隐藏 `stripPrefix`。
- 列表增加“模式”和“地址”列；打开按钮按模式使用 `/app/{path}/` 或 `http://{host}:{当前端口}/`。
- Docker 导入固定为路径模式；子域名模式在子路由编辑表单中手动配置。
- 提示子域名需要通配 DNS/证书。

### 12.6 验收

- 主站 `http://127.0.0.1:3002/` 正常。
- Romm：`mode=subdomain`、`host=romm.192.168.3.218.nip.io`、`target=http://127.0.0.1:40002`，浏览器打开 `http://romm.192.168.3.218.nip.io:3002/` 正常加载，`/assets`、`/api` 均走子域名且无 MIME/404。
- SearXNG：`mode=subdomain`、`host=searxng.192.168.3.218.nip.io`、`target=http://127.0.0.1:8080`，页面和搜索正常。
- 路径模式现有行为不受影响。
- 未匹配的子域名 Host 仍返回 Sun-Panel SPA。

## 13. 响应内容替换（sub_filter）

### 13.1 目标

为路径模式提供类似 nginx `sub_filter` 的响应体替换引擎。规则按路由配置，代码中不包含任何应用名硬编码。

### 13.2 配置

`SubRoute` 增加字段：

```json
{
  "subFilters": [
    { "from": "href=\"/", "to": "href=\"/app/romm/" }
  ],
  "subFilterTypes": ["text/html", "text/css", "application/javascript", "text/javascript"],
  "subFilterOnce": false,
  "subFilterLastModified": false
}
```

- `subFilters`：最多 300 条；`from` 非空，长度 ≤ 2000；`to` 可为空（删除）。
- `subFilterTypes`：为空时默认 `text/html`；`*` 匹配所有 Content-Type。
- `subFilterOnce`：true 时每条规则只替换第一次出现。
- `subFilterLastModified`：false 时删除 `Last-Modified` 和条件请求头；true 时保留。
- 规则按顺序应用；默认大小写不敏感。
- `caseSensitive`（可选）：true 时该规则大小写敏感。以 `url(` 或 `@import` 开头的 CSS 规则默认按大小写敏感处理，避免命中 JS 的 `new URL(/regex/)`。
- 仅路径模式生效；子域名模式忽略。

### 13.3 代理行为

启用 `subFilters` 时：

- 请求头设置 `Accept-Encoding: identity`；`subFilterLastModified=false` 时移除 `If-None-Match`、`If-Modified-Since`。
- 响应 Content-Type 匹配 `subFilterTypes` 时读取响应体（上限 20MB），按规则替换。
- 更新 `Content-Length`，移除 `Transfer-Encoding`、`ETag`、`Content-MD5`；`subFilterLastModified=false` 时移除 `Last-Modified`。
- 改写后的响应设置 `Cache-Control: no-cache`，避免浏览器继续使用目标应用的 `immutable` 缓存；否则带哈希的静态资源 URL 不变时，浏览器不会重新获取改写后的内容。
- 跳过压缩响应、SSE、multipart、206、HEAD。
- 与 `stripPrefix=true` 配合：浏览器请求 `/app/{path}/...`，规则把响应中的根路径改写为 `/app/{path}/...`，代理转发时去掉前缀。

### 13.4 通用规则生成器

UI 提供“生成完整规则”和“仅生成安全规则”，按当前 `path` 和 `target` 生成规则数据：

- HTML 属性：`href="/`、`src="/`、`action="/`、`poster="/`。
- CSS：`url(/`、`url("/`、`url('/`、`@import`；这些规则使用大小写敏感匹配（避免命中 JS 的 `new URL(/regex/)`），生成器会标记 `caseSensitive: true`。
- JS 字符串：仅资源/API/WS 路径（`/assets/`、`/static/`、`/api/`、`/ws`、`/socket`、`/netplay`、`/manifest`、`/icons/`、`/images/`、`/fonts/`、`/favicon`），以及无前导斜杠的 `assets/`、`static/` 变体（替换为相对前缀）。
- 目标绝对地址：`{target}/` → `{prefix}/`。
- 目标 base path 的带引号字符串（`"`、`'`、反引号）：`"{targetPath}"` → `"{prefix}"`，`"{targetPath}/` → `"{prefix}/`；以及 `Path={targetPath}` / `path={targetPath}` → `Path={prefix}` / `path={prefix}`。用于应用把自身 base path 写死在 JS 中的情况（例如 `location.origin + "/deepseek-chat"` 和客户端 cookie `Path=/deepseek-chat`）。
- **不**在 JS 中改写 `/login`、`/search`、`/config` 等路由路径；这些交给应用 router base 和 HTML 属性改写，避免双重前缀。
- Docker 导入路径模式可勾选自动生成上述保守规则；导入后可编辑。
- 应用特定规则（例如 Romm 的 `c({}.BASE_URL)` → `c("/app/romm/")`）由用户在 UI 中添加，不属于引擎硬编码。

### 13.5 验收

- mock 服务：HTML/CSS/JS/JSON 被正确替换，`text/plain` 不替换，`Content-Length` 正确。
- `subFilterOnce=true` 只替换第一次；`subFilterLastModified` 控制 `Last-Modified`。
- SearXNG 路径模式：生成完整规则后 `/app/searxng-path/` 页面和搜索正常，无 MIME/404。
- Romm 路径模式：生成完整规则并添加 `c({}.BASE_URL)` → `c("/app/romm/")` 后 `/app/romm/` 登录页、资源、API 正常，无双重前缀。
- deepseek-chat 路径模式：`subFilterTypes` 包含 `text/javascript`，生成 base path 规则后 JS 中的 `/deepseek-chat` 被改写为 `/app/deepseek-chat`，`/app/deepseek-chat/anthropic/v1/messages` 返回 `text/event-stream` 而不是 SPA HTML。
- 子域名模式、主站路由、SPA fallback、uploads/custom 不受影响。
