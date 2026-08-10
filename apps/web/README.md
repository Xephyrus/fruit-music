# Web 客户端（@fruit-music/web）

Vue 3 + Vite 8 + Pinia 4 + Vue Router 5 + TypeScript。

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

默认打开 `http://127.0.0.1:5173`，API 基址为 `http://127.0.0.1:3000`（需先 `pnpm dev:api`）。  
可通过环境变量 `VITE_API_BASE` 覆盖。

## 构建

```bash
pnpm build:web
```

## 主要页面

- `/` 首页推荐
- `/search` 搜索与搜索记录
- `/history` 最近播放
- `/playlist/:id` 歌单详情
- `/login` 二维码登录

底栏播放器支持进度、音量、歌词面板、播放模式，以及本地会话恢复。
