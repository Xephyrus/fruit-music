# Fruit Music

[![CI](https://github.com/Xephyrus/fruit-music/actions/workflows/ci.yml/badge.svg)](https://github.com/Xephyrus/fruit-music/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)
![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?logo=go&logoColor=white)
![Node.js](https://img.shields.io/badge/Node.js-22-339933?logo=node.js&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vue.js&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-8-646CFF?logo=vite&logoColor=white)
![Pinia](https://img.shields.io/badge/Pinia-4-FFD859?logo=pinia&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-7-3178C6?logo=typescript&logoColor=white)
![pnpm](https://img.shields.io/badge/pnpm-12.30.1-F69220?logo=pnpm&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-API-2496ED?logo=docker&logoColor=white)

网易云音乐 API（Go 移植自 [api-enhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced)）与 Vue 3 Web 客户端：推荐歌单、搜索、收藏、手机验证码登录、底栏播放器与歌词面板，桌面 / 平板 / 手机响应式布局。

## 在线服务

| 项目 | 地址 / 位置 |
| --- | --- |
| Web（Netlify） | <https://fruit-music.netlify.app/> |
| API（阿里云 HTTPS 网关） | <https://120.79.224.130/fruit-music/> |
| 健康检查（经 Netlify 同源代理） | <https://fruit-music.netlify.app/ncm/health> |
| 健康检查（源站） | <https://120.79.224.130/fruit-music/health> |
| ECS 部署目录 / 容器 | `/opt/fruit-music` / `fruit-music-api` |

生产请求链路：浏览器 → Netlify 同源 `/ncm/*` 代理 → 阿里云已有 Caddy HTTPS `:443` 的 `/fruit-music/*` → Docker 内网 `fruit-music-api:3080`。`3080` 只在容器网络中监听，不发布到 ECS 宿主机。

## 界面预览

桌面、平板与手机三种视口下的首页适配：

| 桌面 1920×1080 | 平板 1180×820 | 手机 375×812 |
| :---: | :---: | :---: |
| <img src="docs/screenshots/responsive-1920x1080.png" alt="Desktop 1920×1080" width="360"> | <img src="docs/screenshots/responsive-1180x820.png" alt="Tablet 1180×820" width="360"> | <img src="docs/screenshots/responsive-375x812.png" alt="Mobile 375×812" width="180"> |

<details>
<summary>大图展开</summary>

**1920×1080（桌面）**

<img src="docs/screenshots/responsive-1920x1080.png" alt="Desktop 1920×1080" width="960">

**1180×820（平板）**

<img src="docs/screenshots/responsive-1180x820.png" alt="Tablet 1180×820" width="820">

**375×812（手机）**

<img src="docs/screenshots/responsive-375x812.png" alt="Mobile 375×812" width="375">

</details>

## 技术栈与版本

| 层 | 技术 | 版本 |
| --- | --- | --- |
| 运行时 | Go / Node.js | 1.27.5 / ≥ 20（CI 钉 22） |
| 包管理 | pnpm workspace | 12.30.1 |
| API | Go 标准库 HTTP | — |
| Web | Vue + Vite + Pinia + Vue Router | 3.5 / 8 / 4 / 5 |
| 语言 | TypeScript | 7.x |
| 图标 | Remix Icon | 4.x |
| 容器 | Docker（API 多阶段镜像） | Go 1.27.5-alpine → Alpine 3.24 |

## 前置条件

- Go **1.27.5**（需已加入 `PATH`，可用 `go version` 确认）
- Node.js **≥ 20** + [pnpm](https://pnpm.io/)（仓库锁定 `packageManager: pnpm@12.30.1`）
- 默认 API：`http://127.0.0.1:3080`
- 默认前端：`http://127.0.0.1:5173`

## 安装

```bash
cp .env.example .env
pnpm install
```

切勿提交 `.env`，也不要把真实 Cookie / 凭据贴进聊天或文档。

## 开发

```bash
# 一键并行拉起 API + 前端
pnpm dev

# 或分别启动
pnpm dev:api    # Go API → http://127.0.0.1:3080
pnpm dev:web    # Vite   → http://127.0.0.1:5173
```

浏览器打开 `http://127.0.0.1:5173`。开发态经 Vite 同源代理 `/ncm` → API `3080`（登录 `Set-Cookie` 挂在前端源上，避免跨源丢 Cookie）。生产或直连可用环境变量 `VITE_API_BASE` 覆盖。

### API 开发说明

`pnpm dev:api` 会编译到 `services/api/bin/server`（Windows 下为 `server.exe`）再启动，并默认监听 `127.0.0.1`，避免频繁使用临时 `go run` 路径触发防火墙提示。首次运行仍可能需要在系统防火墙中允许该二进制。

冒烟示例：

```bash
curl -s http://127.0.0.1:3080/
curl -s http://127.0.0.1:3080/health
curl -s "http://127.0.0.1:3080/search?keywords=test&limit=2"
curl -s "http://127.0.0.1:3080/song/url/v1?id=347230&level=exhigh"
```

### 常用脚本

| 命令 | 说明 |
|------|------|
| `pnpm dev` | 并行启动 API + 前端 |
| `pnpm dev:api` | 仅启动 Go API（strip 编译到 `services/api/bin`） |
| `pnpm --filter @fruit-music/api build` | 仅构建 API 二进制（`-ldflags=-s -w`） |
| `pnpm dev:web` | 仅启动 Vite 前端 |
| `pnpm build:web` | 构建前端生产包 |
| `pnpm gen:modules` | 重新生成 API 路由规格（需本地有 api-enhanced module） |
| `docker compose up -d --build` | 构建并启动 API 容器 |
| `make test` | API crypto 相关单测（本地快捷） |
| `cd services/api && go test ./...` | 与 CI 一致的全量 API 测试 |

## 功能概览

**API**

- 约 400+ 路由，对齐 api-enhanced；登录 / 搜索 / 播放 URL / 歌词 / 歌单 / 用户资料等为手工实现
- weapi / eapi / xeapi、匿名 token、可选解灰
- 按路由内存缓存（如歌词 1 天、歌单详情 30 分钟、播放 URL 10 分钟且按 Cookie 区分；登录 / 验证码等不缓存）
- `GET /health`、`GET /healthz` 健康检查（Docker / 编排探测）
- 品牌图标（`favicon`）

**Web**

- 首页推荐、搜索、歌单详情与播放
- 账户页 `/account`：手机号 + 短信验证码登录、个人资料；`/login` 重定向至此
- 收藏 `/library`：我创建 / 收藏的歌单（需登录）
- 最近播放、底栏播放器、歌词面板（含关闭过渡）
- 播放模式（列表循环 / 单曲循环 / 随机）、音量与进度
- 本地搜索记录、播放历史与会话恢复（刷新后恢复曲目，不自动播放）
- 响应式壳层：宽屏侧栏 + 窄屏顶栏导航

主要路由：

| 路径 | 说明 |
| --- | --- |
| `/` | 首页推荐 |
| `/search` | 搜索与搜索记录 |
| `/library` | 我创建 / 收藏的歌单（需登录） |
| `/history` | 最近播放 |
| `/playlist/:id` | 歌单详情（支持播放） |
| `/account` | 账户：手机验证码登录 / 个人页 |

## 仓库结构

```text
apps/web              Vue 3 + Vite + Pinia + Vue Router
services/api          Go API（stdlib HTTP，表驱动生成 + 手工覆盖）
tools/portgen         从 api-enhanced 的 JS module 生成 Go 路由规格
scripts/dev-api.mjs   固定输出路径编译并启动 API（减少防火墙重复弹窗）
scripts/build-api.mjs 生产/CI 用 API 二进制构建
docs/screenshots      响应式适配演示截图
.github/workflows     GitHub Actions CI
```

前端细节见 [apps/web/README.md](apps/web/README.md)。

## Docker

本地容器验证（开发机）：

```bash
# 仓库根目录
docker compose up -d --build
curl -s http://127.0.0.1:3080/health
```

镜像内默认 `HOST=0.0.0.0`，健康检查探测 `GET /health`（亦提供 `/healthz`）。
可用环境变量覆盖 CORS / 解灰等（见 `.env.example` 与 `docker-compose.yml`）。

## 阿里云生产部署

当前生产环境与 `silky-erp`、`nexus-forum` 共用同一台 2C2G 阿里云 ECS。**不在 ECS 上构建镜像**，也不新增宿主机端口：

| 服务 | 宿主机端口 | 生产入口 / 说明 |
| --- | --- | --- |
| `silky-erp` | `80/tcp` | 原有服务，不改动 |
| `nexus-forum` | `443/tcp`、`127.0.0.1:8081` | 原有服务；Caddy 的 `:443` 同时作为共享 HTTPS 网关 |
| `fruit-music` | **无新增宿主机端口** | 仅接入 `nexus-forum_default` 容器网络；服务名 `fruit-music-api` 唯一，内部端口 `3080` |
| 共享 Caddy | 复用 `:443` | 只新增 `/fruit-music/*` 前缀路由到 `fruit-music-api:3080`，其余请求仍走 Nexus |

因此无需修改阿里云安全组（仍只需 `22 / 80 / 443`），也不会占用或重启 `silky-erp` 的 80、`nexus-forum` 的 443 或回环 8081。

### 部署文件

| 文件 | 作用 |
| --- | --- |
| [`deploy/aliyun/docker-compose.yml`](deploy/aliyun/docker-compose.yml) | 独立 Compose 项目 `fruit-music`；无 `ports`，192MB 内存上限，容器名 / 服务名 `fruit-music-api` |
| [`deploy/aliyun/env.docker.example`](deploy/aliyun/env.docker.example) | ECS 的 `.env.docker` 模板（`HOST=0.0.0.0`、`PORT=3080`、CORS 限定 Netlify 源） |
| [`deploy/aliyun/up.sh`](deploy/aliyun/up.sh) | 在 ECS 用已加载镜像启动 / 更新，等待健康检查并探测公网网关 |
| [`deploy/aliyun/Caddyfile.fruit-music.snippet`](deploy/aliyun/Caddyfile.fruit-music.snippet) | 共享 Caddy 的 `/fruit-music/*` 路由片段 |

### 发布 / 更新后端

在开发机（仓库根目录）构建并导出镜像：

```bash
docker build -f services/api/Dockerfile -t fruit-music-api:prod .
mkdir -p dist
docker save -o dist/fruit-music-api-prod.tar fruit-music-api:prod
```

把镜像、`deploy/aliyun/` 和 `.env.docker` 上传到 ECS 的 `/opt/fruit-music/`（`.env.docker` 权限建议 `600`，仅留在服务器），然后登录 ECS：

```bash
cd /opt/fruit-music
docker load -i dist/fruit-music-api-prod.tar
docker compose -f deploy/aliyun/docker-compose.yml --env-file .env.docker \
  up -d --no-build --wait --wait-timeout 90
sudo bash deploy/aliyun/up.sh
```

只更新环境变量或脚本后，使用 `--force-recreate fruit-music-api` 让容器重新读取 `.env.docker`。镜像打标签后可直接重建回滚。

### 共享 Caddy 网关（一次性配置，已生效）

ECS 上的 `/opt/nexus-forum/deploy/caddy/Caddyfile` 在 `https://120.79.224.130` 站点块内加入了 [`Caddyfile.fruit-music.snippet`](deploy/aliyun/Caddyfile.fruit-music.snippet) 的 `handle_path /fruit-music/*`；安装前已备份为 `Caddyfile.before-fruit-music-20261222`。修改配置必须先校验，再热重载（不重启 Caddy 容器）：

```bash
docker exec nexus-forum-caddy-1 caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
docker exec nexus-forum-caddy-1 caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile
```

若以后重装 / 重建 Nexus Forum 覆盖了该 Caddyfile，请重新加入此片段并热重载；不要为 Fruit Music 单独占用 80 或 443。

### 验证

```bash
curl -fsS https://120.79.224.130/fruit-music/health
curl -fsS "https://120.79.224.130/fruit-music/search?keywords=Beyond&limit=1&type=1"
curl -fsS https://fruit-music.netlify.app/ncm/health
curl -fsS http://120.79.224.130/api/v1/health   # silky-erp 仍在 80
curl -fsS https://120.79.224.130/api/v1/health  # nexus-forum 仍在 443
```

### 前端发布

Netlify 站点 `fruit-music` 已连接 GitHub 仓库 `master`，推送到 `master` 会自动构建并部署。生产构建默认请求同源 `/ncm`，由 [`apps/web/public/_redirects`](apps/web/public/_redirects) 代理到 `https://120.79.224.130/fruit-music/:splat`，同时提供 Vue Router 的 SPA 回退。生产环境不需要 `VITE_API_BASE`；仍可在构建时用它显式覆盖（例如直连源站）。

## CI

GitHub Actions：[`.github/workflows/ci.yml`](.github/workflows/ci.yml)

- 触发：`push` / `pull_request`（`main` / `master`）
- 工具链：Go **1.27.5**、Node.js **22**、pnpm **12.30.1**
- `quality`：`pnpm install --frozen-lockfile` → `go test ./...` → 构建 API 二进制 → 构建 Web
- `docker`：quality 通过后构建 API 镜像（不推送）

## 重新生成接口

从仓库根目录执行（将 `-src` 指向本机 api-enhanced 的 `module` 目录）：

```bash
go run ./tools/portgen \
  -src /path/to/api-enhanced/module \
  -out ./services/api/internal/module
```

生成结果为表驱动文件（`specs_gen.go` 等），不再为每个接口单独生成一个 handler 文件。  
手写覆盖见 `services/api/internal/module/manual*.go`。

更多细节见 [tools/portgen/README.md](tools/portgen/README.md)。

## 配置

复制 `.env.example` 为 `.env`。常用项：

| 变量 | 说明 |
|------|------|
| `HOST` / `PORT` | API 监听地址（默认 `127.0.0.1:3080`） |
| `CORS_ALLOW_ORIGIN` | 前端源，逗号分隔 |
| `ENABLE_GENERAL_UNBLOCK` | 是否启用通用解灰 |
| `ENABLE_RANDOM_CN_IP` | 是否随机国内 IP |
| `NETEASE_COOKIE` | 可选服务端 Cookie（一般本地登录即可） |

前端默认走同源 `/ncm` 代理（开发由 Vite、生产由 Netlify `_redirects` 转发）；可选 `VITE_API_BASE` 显式覆盖为其他 API 基址。

## 许可证

本项目采用 [MIT License](./LICENSE) 开源。

在遵守 MIT 许可的前提下，你可以自由地使用、复制、修改、合并、发布、再许可和/或出售本软件的副本，并允许向其提供本软件的人这样做。使用本软件时须保留版权声明与许可声明；软件按「原样」提供，不附带任何明示或暗示的担保。

完整条款见仓库根目录 [LICENSE](./LICENSE) 文件。

## 说明

本项目仅供个人学习与本地调试，请遵守网易云音乐服务条款与相关法律法规。第三方服务与接口的使用须自行承担相应责任。

- 密钥与 Cookie 仅放在 `.env` / 本地环境，勿提交仓库
- 曾暴露过的凭据立即轮换
