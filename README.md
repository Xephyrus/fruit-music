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

网易云音乐风格的本地听歌台：Go API + Vue 3 Web 客户端，支持推荐歌单、搜索、收藏、手机验证码登录、关注与粉丝、我的动态、播放队列、键盘快捷键、歌词面板与响应式布局。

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

Windows 上前端脚本经 `node` 直接启动 Vite。若仍遇到 cmd 批处理乱码提示，可在仓库根目录自建本地 `.npmrc`（已在 `.gitignore` 中忽略，勿提交）：

```ini
script-shell=powershell.exe
```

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
| `pnpm gen:modules` | 重新生成 API 路由规格（需本地上游 module 源） |
| `docker compose up -d --build` | 构建并启动 API 容器 |
| `make test` | API crypto 相关单测（本地快捷） |
| `cd services/api && go test ./...` | 与 CI 一致的全量 API 测试 |

## 功能概览

**API**

- 约 400+ 路由；登录 / 搜索 / 播放 URL / 歌词 / 歌单 / 用户资料等为手工实现
- weapi / eapi / xeapi、匿名 token、可选解灰
- 播放 URL 按音质选择编码（`lossless` / `hires` / `jymaster` 走 FLAC，其余默认 MP3）；空音源响应不写入缓存，避免瞬时失败被缓存 10 分钟
- 用户动态 `/user/event` 支持 `limit` / `lasttime` 游标分页，并裁剪响应为页面所需字段（正文、图片、用户、分享歌曲 / 歌单与计数），避免大响应经 Netlify 代理时传输过慢
- 按路由内存缓存（如歌词 1 天、歌单详情 30 分钟、播放 URL 10 分钟且按 Cookie 区分；登录 / 验证码等不缓存）
- `GET /health`、`GET /healthz` 健康检查（Docker / 编排探测）
- 品牌图标（`favicon`）

**Web**

- 首页推荐、搜索、歌单详情与播放；请求具备错误提示、空结果提示与搜索 / 歌单切换时的竞态保护
- 账户页 `/account`：手机号 + 短信验证码登录（前端校验大陆 11 位号与 4–8 位数字验证码）、个人资料；登录 / 退出使用项目内 SVG 图标；`/login` 重定向至此
- 关注 `/account/follows` 与粉丝 `/account/followeds`：头像、昵称、签名 / 粉丝数，支持加载更多
- 我的动态 `/account/events`：图文动态（长文展开 / 收起）、分享单曲直接播放、分享歌单跳转、点赞 / 评论 / 转发计数与游标加载更多
- 收藏 `/library`：我创建 / 收藏的歌单（需登录），并展示「我喜欢的音乐」（首批 100 首可直接播放）
- 最近播放与播放历史：记录续播位置、支持从上次进度继续播放、可单条移除
- 歌曲列表将播放器当前曲目标记为选中行（渐变底、细描边、金色歌名）；播放中显示音量图标，暂停时显示暂停图标
- 底栏播放器、歌词面板（含关闭过渡）与播放队列面板（切歌、移出队列、当前曲高亮、互斥开关）
- 播放模式：列表循环 → 不连播 → 单曲循环 → 随机播放；随机模式一轮内不重复，上一首可回退
- VIP 试听：进度条按完整曲长显示，小圆点标记试听终点，拖动与快捷键在可播区间内生效
- 键盘快捷键与 Media Session（系统媒体控制 / 锁屏元数据）；歌词与队列面板打开时焦点进入面板、Tab 循环、Esc 关闭
- 无可用音源时停在当前曲，不连续扫描队列；桌面右下角 / 移动端 Toast 弹出错误 Message，未登录遇到权限墙时提示登录并提供「去登录」入口
- 本地搜索记录、播放历史与会话恢复（刷新后恢复曲目，不自动播放）
- 异步列表使用骨架屏（首页推荐、歌单 / 搜索 / 收藏曲目、歌词、关注 / 粉丝、动态）；关注 / 粉丝 / 动态的初始加载至少显示 320ms，避免快接口导致骨架一闪而过
- 响应式壳层：宽屏侧栏 + 窄屏顶栏导航
- 媒体 URL 强制 HTTPS，避免生产环境混合内容拦截

### 播放器快捷键

焦点在输入框、文本域、下拉框或可编辑区域时不拦截快捷键；歌词 / 队列面板打开时仅保留 `L` / `Q` 切换。

| 快捷键 | 功能 |
| --- | --- |
| `Space` | 播放 / 暂停 |
| `←` / `→` | 快退 / 快进 5 秒 |
| `↑` / `↓` | 音量升高 / 降低 5% |
| `N` / `P` | 下一首 / 上一首 |
| `M` | 静音 / 取消静音 |
| `L` | 打开 / 关闭歌词面板（并关闭队列） |
| `Q` | 打开 / 关闭播放队列（并关闭歌词） |
| `Esc` | 关闭当前打开的歌词 / 队列面板 |

主要路由：

| 路径 | 说明 |
| --- | --- |
| `/` | 首页推荐 |
| `/search` | 搜索与搜索记录 |
| `/library` | 我创建 / 收藏的歌单（需登录） |
| `/history` | 最近播放 |
| `/playlist/:id` | 歌单详情（支持播放） |
| `/account` | 账户：手机验证码登录 / 个人页 |
| `/account/follows` | 关注列表（需登录） |
| `/account/followeds` | 粉丝列表（需登录） |
| `/account/events` | 我的动态：图文、分享歌曲 / 歌单与游标分页（需登录） |

## 仓库结构

```text
apps/web              Vue 3 + Vite + Pinia + Vue Router
services/api          Go API（stdlib HTTP，表驱动生成 + 手工覆盖）
tools/portgen         从上游 JS module 生成 Go 路由规格
scripts/dev-api.mjs   固定输出路径编译并启动 API（减少防火墙重复弹窗）
scripts/build-api.mjs 生产/CI 用 API 二进制构建
deploy/aliyun         阿里云 ECS 部署 Compose / 环境模板 / 网关片段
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

生产 API 跑在阿里云 ECS 的 Docker 中：**不在 ECS 上构建镜像**，也不新增宿主机端口。容器接入已有 HTTPS 网关所在的 Docker 网络，仅通过路径前缀 `/fruit-music/*` 对外提供服务；API 只在容器网络内监听 `3080`。

安全组仍只需 `22 / 80 / 443`，不必为 Fruit Music 单独开放端口。

生产 `.env.docker` 设置 `ENABLE_RANDOM_CN_IP=true`：经 Netlify 代理请求上游时，部分出口 IP 会拿到空的播放地址；开启后后端使用随机国内 IP 访问上游，避免前端误报“暂无可用音源”。

### 部署文件

| 文件 | 作用 |
| --- | --- |
| [`deploy/aliyun/docker-compose.yml`](deploy/aliyun/docker-compose.yml) | 独立 Compose 项目 `fruit-music`；无 `ports`，192MB 内存上限，容器名 / 服务名 `fruit-music-api` |
| [`deploy/aliyun/env.docker.example`](deploy/aliyun/env.docker.example) | ECS 的 `.env.docker` 模板（`HOST=0.0.0.0`、`PORT=3080`、CORS 限定 Netlify 源） |
| [`deploy/aliyun/up.sh`](deploy/aliyun/up.sh) | 在 ECS 用已加载镜像启动 / 更新，等待健康检查并探测公网网关 |
| [`deploy/aliyun/Caddyfile.fruit-music.snippet`](deploy/aliyun/Caddyfile.fruit-music.snippet) | HTTPS 网关的 `/fruit-music/*` 路由片段 |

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
# 加载前保留当前可回滚镜像
docker tag fruit-music-api:prod fruit-music-api:rollback-$(date +%Y%m%d-%H%M%S)
docker load -i dist/fruit-music-api-prod.tar
docker compose -f deploy/aliyun/docker-compose.yml --env-file .env.docker \
  up -d --no-build --wait --wait-timeout 90
sudo bash deploy/aliyun/up.sh
```

只更新环境变量或脚本后，使用 `--force-recreate fruit-music-api` 让容器重新读取 `.env.docker`。需要回滚时把保留的镜像重新标记为 `fruit-music-api:prod`，再执行 `docker compose ... up -d --no-build --force-recreate --wait` 即可。2026-12-22 21:06 本轮后端更新前的稳定镜像保留为 `fruit-music-api:rollback-20261222-2100`。

### HTTPS 网关（一次性配置）

将 [`Caddyfile.fruit-music.snippet`](deploy/aliyun/Caddyfile.fruit-music.snippet) 中的 `handle_path /fruit-music/*` 并入 ECS 上现有 Caddy 站点配置，使 `/fruit-music/*` 反代到 `fruit-music-api:3080`。修改后先 `caddy validate`，再 `caddy reload`（热重载，勿单独占用 80/443）。

### 验证

```bash
curl -fsS https://120.79.224.130/fruit-music/health
curl -fsS "https://120.79.224.130/fruit-music/search?keywords=Beyond&limit=1&type=1"
curl -fsS https://fruit-music.netlify.app/ncm/health
```

### 前端发布

Netlify 站点已连接本仓库 `master`，推送后自动构建部署。生产默认请求同源 `/ncm`，由 [`apps/web/public/_redirects`](apps/web/public/_redirects) 代理到 `https://120.79.224.130/fruit-music/:splat`，并提供 Vue Router SPA 回退。生产一般不需要 `VITE_API_BASE`；构建时仍可用它覆盖 API 基址。

## CI

GitHub Actions：[`.github/workflows/ci.yml`](.github/workflows/ci.yml)

- 触发：`push` / `pull_request`（`main` / `master`）
- 工具链：Go **1.27.5**、Node.js **22**、pnpm **12.30.1**
- Actions：`actions/checkout@v7`、`actions/setup-go@v7`、`actions/setup-node@v7`、`pnpm/action-setup@v6`（Node 24 runtime，避免 Node 20 弃用警告）
- `quality`：`pnpm install --frozen-lockfile` → `go test ./...` → 构建 API 二进制 → 构建 Web
- `docker`：quality 通过后构建 API 镜像（不推送）

## 重新生成接口

从仓库根目录执行（将 `-src` 指向本机上游 `module` 目录）：

```bash
go run ./tools/portgen \
  -src /path/to/upstream/module \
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
| `ENABLE_RANDOM_CN_IP` | 是否随机国内 IP；生产环境建议 `true`（Netlify 代理出口可能拿不到播放地址） |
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
