# Fruit Music

本地开发的网易云音乐 API（Go 移植自 [api-enhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced)）与 Vue 3 Web 客户端。

## 环境要求

- Go **1.26.5**（需已加入 `PATH`，可用 `go version` 确认）
- Node.js **≥ 20** + [pnpm](https://pnpm.io/)（仓库锁定 `pnpm@11`）
- 默认 API：`http://127.0.0.1:3000`
- 默认前端：`http://127.0.0.1:5173`

## 目录结构

```
apps/web              Vue 3 + Vite + Pinia + Vue Router
services/api          Go API（stdlib HTTP，表驱动生成 + 手工覆盖）
tools/portgen         从 api-enhanced 的 JS module 生成 Go 路由规格
scripts/dev-api.mjs   固定输出路径编译并启动 API（减少防火墙重复弹窗）
```

## 功能概览

**API**

- 约 400+ 路由，对齐 api-enhanced；登录 / 搜索 / 播放 URL / 歌词 / 歌单等为手工实现
- weapi / eapi / xeapi、匿名 token、可选解灰
- `GET /favicon.ico` 品牌图标

**Web**

- 首页推荐、搜索、歌单、二维码登录、底栏播放器
- 歌词滚动、音量调节、播放模式（列表循环 / 单曲循环 / 随机）
- 本地搜索记录、播放历史与进度、音量；刷新后恢复上次曲目（不自动播放）

## 快速开始

```bash
cp .env.example .env
pnpm install
pnpm approve-builds esbuild   # 若 pnpm 提示需要批准构建脚本

# 终端 1：API
pnpm dev:api

# 终端 2：前端
pnpm dev:web
```

浏览器打开 `http://127.0.0.1:5173`。前端默认请求 `http://127.0.0.1:3000`，可用环境变量 `VITE_API_BASE` 覆盖。

### API 开发说明

`pnpm dev:api` 会编译到 `services/api/bin/server`（Windows 下为 `server.exe`）再启动，并默认监听 `127.0.0.1`，避免频繁使用临时 `go run` 路径触发防火墙提示。首次运行仍可能需要在系统防火墙中允许该二进制。

冒烟示例：

```bash
curl -s http://127.0.0.1:3000/
curl -s "http://127.0.0.1:3000/search?keywords=test&limit=2"
curl -s "http://127.0.0.1:3000/song/url/v1?id=347230&level=exhigh"
curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:3000/favicon.ico
```

### 常用脚本

| 命令 | 说明 |
|------|------|
| `pnpm dev:api` | 启动 Go API |
| `pnpm dev:web` | 启动 Vite 前端 |
| `pnpm build:web` | 构建前端生产包 |
| `pnpm gen:modules` | 重新生成 API 路由规格（需本地有 api-enhanced module） |
| `make test` | 运行 API 相关单元测试 |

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
| `HOST` / `PORT` | API 监听地址（默认 `127.0.0.1:3000`） |
| `CORS_ALLOW_ORIGIN` | 前端源，逗号分隔 |
| `ENABLE_GENERAL_UNBLOCK` | 是否启用通用解灰 |
| `ENABLE_RANDOM_CN_IP` | 是否随机国内 IP |

## 技术栈（当前）

| 层 | 技术 |
|----|------|
| API | Go 1.26、纯标准库 |
| Web | Vue 3.5、Vite 8、Pinia 4、Vue Router 5、TypeScript 7、Remix Icon |

## 许可证

本项目采用 [MIT License](LICENSE) 开源。

在遵守 MIT 许可的前提下，你可以自由地使用、复制、修改、合并、发布、再许可和/或出售本软件的副本，并允许向其提供本软件的人这样做。使用本软件时须保留版权声明与许可声明；软件按「原样」提供，不附带任何明示或暗示的担保。

完整条款见仓库根目录 [LICENSE](LICENSE) 文件。

## 说明

本项目仅供个人学习与本地调试，请遵守网易云音乐服务条款与相关法律法规。第三方服务与接口的使用须自行承担相应责任。
