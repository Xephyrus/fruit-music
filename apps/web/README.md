# Web 客户端（@fruit-music/web）

Vue 3.5 + Vite 8 + Pinia 4 + Vue Router 5 + TypeScript 7。

响应式演示截图见仓库根目录 [README](../../README.md#界面预览) 与 [`docs/screenshots/`](../../docs/screenshots/)。

## 开发

在仓库根目录：

```bash
pnpm install
pnpm dev:web
```

或仅针对本包：

```bash
pnpm --filter @fruit-music/web dev
```

默认打开 `http://127.0.0.1:5173`，开发态经 Vite 代理请求 `/ncm` → API `3080`（需先 `pnpm dev:api`）。
生产态同样默认使用同源 `/ncm`，由 [`public/_redirects`](public/_redirects) 代理到阿里云 HTTPS 网关。
如需直连其他 API，可用环境变量 `VITE_API_BASE` 覆盖。

## 构建

```bash
pnpm build:web
```

构建产物包含 `_redirects`：`/ncm/*` → `https://120.79.224.130/fruit-music/:splat`，以及供 Vue Router 深链接使用的 `/*` → `/index.html` 回退。
推送 `master` 后 Netlify 自动构建发布；线上地址为 <https://fruit-music.netlify.app/>，可用 `https://fruit-music.netlify.app/ncm/health` 检查同源代理与后端连通性。

## 主要页面

| 路径 | 说明 |
| --- | --- |
| `/` | 首页推荐 |
| `/search` | 搜索与搜索记录 |
| `/library` | 我创建 / 收藏的歌单（需登录） |
| `/history` | 最近播放 |
| `/playlist/:id` | 歌单详情（支持播放） |
| `/account` | 账户：手机验证码登录（前端格式校验）/ 个人页；`/login` 重定向至此 |

底栏播放器支持进度、音量、歌词面板、播放模式，以及本地会话恢复。未登录且拿不到播放地址时提示登录并提供「去登录」链接，不再自动跳下一首。宽屏为左侧导航，窄屏为顶部导航。

开发脚本通过 `node ./node_modules/vite/bin/vite.js` 启动（见 `package.json`），配合仓库根 `.npmrc` 的 PowerShell `script-shell`，减轻 Windows 下 Ctrl+C 乱码提示。
