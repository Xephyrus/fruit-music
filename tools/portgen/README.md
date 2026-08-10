# portgen

从 [api-enhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) 的 JavaScript `module` 目录生成 Go 路由规格，供 `services/api` 使用。

## 用法

在 **fruit-music 仓库根目录**：

```bash
go run ./tools/portgen \
  -src /path/to/api-enhanced/module \
  -out ./services/api/internal/module
```

| Flag | 默认 | 说明 |
|------|------|------|
| `-src` | 自动探测同级/常见相对路径下的 `api-enhanced/module` | JS 模块目录 |
| `-out` | `services/api/internal/module` | Go 输出目录 |

也可用根目录脚本（需自行保证 `-src` 有效）：

```bash
pnpm gen:modules
```

## 产物

表驱动生成（非「一接口一文件」）：

- `specs_gen.go` — `GeneratedDefs()`（`[]GenSpec`：URI / crypto / data）
- `broken_gen.go` — 跳过的坏桩与统计注释
- 运行时（手写）：`gen_runtime.go`（`GenSpec`、`specsToDefs`）

会跳过 `ManualDefs()` 已覆盖的路由；占位 URI（如 `/api/`）与未解析的 `${...}` 不会注册，并记入 `broken_gen.go`。  
每次运行会清理输出目录中旧的 `{name}_gen.go` / `register_gen.go`。

## 解析规则（摘要）

- 路由命名与 api-enhanced 一致（如 `login_cellphone.js` → `/login/cellphone`）
- crypto 来自 `createOption(query, ...)`
- 简单模块映射 `query.field` → `q.String` / `q.Int` 等
- 复杂模块输出带 `Complex: true` 的薄桩，热路径请继续手写

详见仓库根 [README.md](../../README.md)。
