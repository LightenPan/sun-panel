# AGENTS.md

This file provides guidance to coding agents when working with code in this repository.

## Build artifacts

- Do not commit or push build artifacts, generated files, or local runtime data.
- This includes, but is not limited to:
  - `dist/`, `node_modules/`, `runtime/`
  - `service/assets/bindata.go`
  - `service/web/`, `service/database/`, `service/uploads/`, `service/custom/`, `service/plugins/`
  - compiled binaries (`sun-panel`, `*.exe`, `*.so`, `*.dll`, `*.a`, `*.o`), archives, logs, and local database files
- Commit only source code, configuration examples, documentation, and tests.
- Do not use `git add -f` to add ignored build output unless the user explicitly requests it.
- Before committing, inspect `git status --short` and confirm that no build artifact is staged.

## Project overview

Sun-Panel is a self-hosted server/NAS navigation panel and browser homepage. This repository contains two separately built applications:

- **Frontend** (repo root): Vue 3 + TypeScript + Vite SPA in `src/`, built with pnpm.
- **Backend** (`service/`): Go + Gin API server and static file host, a separate Go module named `sun-panel` (internal imports are `sun-panel/...`).

The backend serves the built SPA from `web_path` (default `./web`) and rewrites the `{{__title__}}` / `{{__faviconSrc__}}` placeholders in `index.html` on every SPA fallback. Uploaded files are served from `/uploads`, user custom JS/CSS from `/custom`, and frontend API calls go to `/api`.

The README notes the project is currently partly closed-source; the PRO/licensing code in `biz/proAuth.go` talks to an external service (`auth.sun-panel.top` and a spare host). Deployment docs: https://doc.sun-panel.top.

There is no automated test suite (no Go `_test.go` files and no Vitest/Jest config), so do not claim tests were run.

## Commands

### Frontend (pnpm, from repo root)

- `pnpm install` — install dependencies.
- `pnpm bootstrap` — install dependencies and install Husky hooks (`husky install`).
- `pnpm dev` — Vite dev server at `0.0.0.0:1002`; proxies `/api`, `/uploads`, `/custom`, and `/favicon.ico` to `VITE_APP_API_BASE_URL` (default `http://127.0.0.1:3002/`).
- `pnpm type-check` — `vue-tsc --noEmit`.
- `pnpm lint` / `pnpm lint:fix` — ESLint using the `@antfu` config.
- `pnpm build` — runs `add-version`, `type-check`, and `vite build` in parallel. `add-frontend-version.js` rewrites `VITE_APP_VERSION` in `.env`, so the build mutates a tracked file.
- `pnpm preview` — preview the production build.

### Backend (Go, from `service/`)

Requires Go 1.21+ and CGO (the SQLite driver is `mattn/go-sqlite3`). `service/assets/bindata.go` is gitignored and must be generated before building/running:

```bash
go install -a -v github.com/go-bindata/go-bindata/...@latest
go install -a -v github.com/elazarl/go-bindata-assetfs/...@latest
cd service
go-bindata-assetfs -debug -o=assets/bindata.go -pkg=assets assets/...   # dev: reads assets from disk
# production: omit -debug
```

- `go run main.go` — run the server. Always name `main.go` explicitly: `service/docker.go` is a separate debug program with its own `main()` in the same package, so `go run .`, `go build .`, and `go test ./...` do not compile.
- `go build -o sun-panel --ldflags="-X sun-panel/global.RUNCODE=release" main.go`.
- CLI flags: `-config-path ./conf` (default), `-config-reset` (regenerate `conf.ini` from the embedded example and exit), `-password-reset` (reset the first admin's password to `12345678` and exit).
- Default ports: HTTP `3002`; HTTPS `3003` is started only when cert paths are configured.
- Default admin account: `admin@sun.cc` / `12345678`.

On first run the backend creates `service/conf/conf.ini` and `conf.example.ini`, copies language files to `service/lang/`, creates `service/database/database.db`, and expects `web_path` (default `./web`) to exist — it exits if that directory is missing. For local backend work, build the frontend and copy `dist/` to `service/web/`, or set `web_path=../dist` in `service/conf/conf.ini`.

### Full / Docker builds

- `./build.sh -f` — build the frontend only.
- `./build.sh -r` — build the frontend, regenerate bindata, then cross-compile release binaries (linux/amd64, linux/arm, linux/arm64, windows/amd64) plus musl builds. Requires cross-compilers and downloads musl toolchains.
- `docker build -t sun-panel .` — multi-stage build: Node builds the SPA, Go embeds assets and builds the server, and the final Alpine image serves both. The image runs `./sun-panel -config-reset` during the build.
- `docker-compose.yml` runs the published `hslr/sun-panel:latest` image, not the local Dockerfile.

## Backend architecture (`service/`)

Startup: `main.go` → `initialize.InitApp()` (logging, CLI, INI config, backend i18n, DB + auto-migrate, Redis if configured, token caches, system-setting cache, PRO auth goroutines) → `router.InitRouters()`.

Request flow: `router/` (route registration and middleware) → `api/api_v1/` (HTTP handlers) → `biz/` (business logic) → `models/` (GORM models) / `lib/` (reusable packages).

- `router/system` — login, users, files, notices, module config, system monitor, Open API management, captcha. `router/panel` — item icons/groups, user config, global settings, PRO auth. `router/docker` — container management. `router/openness` — unauthenticated/public endpoints. `router/openApi` — external API mounted at `/openapi/v1` with its own token auth.
- `api/api_v1/common/apiReturn` builds the response envelope; `common/base` has current-user, validation, and upload helpers; `common/apiData` holds request/response structs; `middleware` has `LoginInterceptor`, `AdminInterceptor`, and `PublicModeInterceptor`.
- `global/` holds process-wide singletons (`Config`, `Db`, `Logger`, `UserToken`, `CUserToken`, `SystemSetting`, `RedisDb`). `initialize/` wires them in order; follow that order when adding a new singleton.
- `lib/cache` and `lib/queue` abstract memory vs Redis behind generics; `global.NewCache` / `global.NewQueuer` select the driver from `conf.ini`.
- `assets/` (embedded via go-bindata) contains `conf.example.ini`, backend language files, and `version`. Regenerate bindata after editing these files.
- `version` format is `<code>|<version>` (e.g. `20|1.7.0-beta25-03-20`), parsed by `cmn.GetSysVersionInfo()`; `build.sh` derives release names from it.

### API and auth conventions

- Every API response is HTTP 200 with `{ "code": int, "msg": string, "data": any }`; `code == 0` means success. The frontend axios wrapper rejects any non-zero code, so error handling is code-based, not HTTP-status-based.
- Error codes live in `api/api_v1/common/apiReturn/ErrorCode.go` (and the parallel `openAPI_v1` package). The frontend duplicates the subset it handles in `src/enums/errorCode/index.ts`; keep both sides in sync.
- The backend reads the session token from the `token` header (the axios instance also sends `Authorization: Bearer`, but middleware uses `token`). Login returns a derived cToken (UUID + md5) stored in `global.CUserToken`, which maps to the real persistent user token; `LoginInterceptor` resolves it and puts `models.User` into the Gin context under `userInfo`.
- `PublicModeInterceptor` allows unauthenticated access by impersonating a configured public user (visitor mode). `AdminInterceptor` requires `role == 1`. The external Open API uses a separate DB-backed token from `OpenApiToken`.
- Handlers bind JSON with `c.ShouldBindBodyWith(..., binding.JSON)`, validate with `base.ValidateInputStruct`, and return through `apiReturn` helpers.

## Frontend architecture (`src/`)

- Vue 3 `<script setup>` + TypeScript, Pinia, vue-router (history mode), naive-ui, Tailwind + Less, vue-i18n (default `zh-CN`, also `en-US`), Iconify plus a local SVG sprite (`src/assets/svg-icons` via `virtual:svg-icons-register`). `@/` aliases `src/`.
- `src/main.ts` bootstraps assets, stores, i18n, and router. There are only a few routes (`/`, `/login`, 404/500, `/clear`); most UI is modal-based, launched from `src/views/home/index.vue`. Management screens live in `src/components/apps/`, desk widgets in `src/components/deskModule/`, and shared widgets in `src/components/common/`.
- Built-in apps are registered in two places: export the component in `src/components/apps/index.ts` and add it to `systemApps` in `src/utils/cmn/builtInApps.ts` (which also controls role visibility).
- API modules in `src/api/` mirror backend routes and call through `src/utils/request` (POST by default; use `get` explicitly for GET). The wrapper adds `token` and `lang` headers. Base URL comes from `VITE_GLOB_API_URL=/api`.
- Pinia modules live in `src/store/modules/`; state is persisted to localStorage via `src/utils/storage` (keys such as `AUTH_TOKEN`, `userStorage`, `panelStorage`, `appSetting`). Panel item data is cached in `panelStorage` for instant first render; the backend setting `isDisableItemCardCache` turns this off.
- Global type namespaces (`Panel`, `GlobalSetting`, `Common`, `User`, `Login`, `Docker`, etc.) are in `src/typings/*.d.ts`; enums are in `src/enums/`.
- UI strings go through `src/locales/zh-CN.json` and `en-US.json`; backend message strings go through `service/assets/lang/zh-cn.ini` and `en-us.ini`. Add keys to both languages.
- PWA is opt-in via `VITE_GLOB_APP_PWA=true`; `vite-plugin-pwa` caches the app shell and uses NetworkFirst for `/custom/`.

### Frontend/backend coupling points

- `index.html` contains `{{__title__}}` and `{{__faviconSrc__}}`, replaced by the backend on every SPA fallback. It also unconditionally loads `/custom/index.css` and `/custom/index.js` for user customizations.
- `src/views/docker/` and `src/router/docker.ts` are legacy (the route is commented out); the live Docker UI is `src/components/apps/DockerManage/`. Avoid editing the legacy copies.
- `service/docker.go` is a standalone debug program, not part of the server build.

## Conventions and tooling

- Commit messages must follow Conventional Commits (`feat:`, `fix:`, ...). Husky runs commitlint on `commit-msg` and lint-staged (`pnpm lint:fix` on staged `ts`/`tsx`/`vue` files) on `pre-commit`.
- Frontend style is enforced by ESLint `@antfu`: no semicolons, single quotes, 2-space indentation. Prettier is intentionally disabled in `.vscode/settings.json`.
- Go code uses standard `gofmt`; comments and many backend strings are Chinese, while frontend UI text is internationalized.
- `.env` is tracked; `pnpm build` rewrites `VITE_APP_VERSION` in it.
- Do not edit generated `service/assets/bindata.go` by hand (it is gitignored); regenerate it.
- `package-lock.json` exists, but the project uses pnpm (`pnpm-lock.yaml`, Dockerfile, and build scripts).
