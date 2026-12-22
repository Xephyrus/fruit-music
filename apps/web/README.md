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
| `/account/follows` | 关注列表：头像、昵称、签名 / 粉丝数、加载更多 |
| `/account/followeds` | 粉丝列表：头像、昵称、签名 / 粉丝数、加载更多 |
| `/account/events` | 我的动态：图文（长文展开）、分享歌单 / 单曲卡片、统计与游标分页 |

底栏播放器支持进度、音量、歌词面板、播放队列、键盘快捷键、Media Session 与本地会话恢复。拿不到播放地址时停在当前曲，不会连续跳过队列找源；桌面右下角 / 移动端 Toast 弹出错误 Message，未登录遇到权限墙时提示登录并提供「去登录」链接。宽屏为左侧导航，窄屏为顶部导航。

## 播放器与交互

- 播放模式：列表循环 → 不连播 → 单曲循环 → 随机播放（随机模式一轮内不重复，上一首可回退）。
- 播放队列：底栏「播放队列」按钮或 `Q` 打开；支持切换队列曲目、移出队列；歌词与队列面板互斥。
- 键盘：`Space` 播放 / 暂停，`←` / `→` 快退 / 快进 5 秒，`↑` / `↓` 音量，`N` / `P` 切歌，`M` 静音，`L` 歌词，`Q` 队列，`Esc` 关闭当前面板。输入框或编辑区域内不拦截。
- 焦点与无障碍：歌词 / 队列为模态对话框（`role="dialog"`、`aria-modal`），打开时聚焦关闭按钮并限制 Tab 在面板内循环；按钮提供键盘可见焦点样式。
- VIP 试听：进度按完整曲长显示，试听终点以进度条上的小圆点标记，拖动 / 快捷键 seek 限制在可播区间。
- Media Session：同步歌曲、歌手、封面与播放状态，支持系统媒体键的上 / 下一首、播放 / 暂停与快进 / 快退。
- 播放失败反馈：源站无可用 URL 时仅尝试当前曲的音质档位，随后停止并弹出全局 Message（Teleport 到 body，右下角定位；≤720px 为通栏 Toast），不会自动向后翻找其它歌曲。
- 收藏页展示「我喜欢的音乐」前 100 首；最近播放支持从上次进度继续与单条移除；搜索 / 歌单异步加载有竞态保护与本地错误 / 空结果提示。
- 歌曲列表中播放器当前曲目（包含已暂停的选中曲）会高亮显示并替换行号图标，搜索、歌单、最近播放和收藏页共用此状态。
- 异步列表使用骨架屏组件（`SongListSkeleton`、`PlaylistGridSkeleton`、`LyricLinesSkeleton`、`UserListSkeleton`、`EventListSkeleton`）；关注 / 粉丝 / 动态初始加载至少显示 320ms，避免快接口导致闪烁。
- 字体标题笔划资源位于 [`src/assets/title-brush.svg`](src/assets/title-brush.svg)，播放 / 暂停、登录 / 退出使用本地 SVG 图标组件 [`src/components/icons/`](src/components/icons/)。
- `EventsView` 支持动态 json 既为字符串又为压缩对象（后端 `/user/event` 已裁剪响应字段以降低经 Netlify 代理的传输耗时）。

开发脚本通过 `node ./node_modules/vite/bin/vite.js` 启动（见 `package.json`），减轻 Windows 下经 `vite.CMD` 触发的 Ctrl+C 乱码提示。
