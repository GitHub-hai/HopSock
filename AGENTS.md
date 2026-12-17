# HopSock Agent Guide

## 技术栈与构建约定
- **后端**：Go + Wails v2（`go.mod` 模块名 `hopsock`）。
- **前端**：`frontend/dist/` 下原生 HTML5 + Tailwind CSS v4 + Alpine.js v3（离线文件位于 `frontend/dist/assets/vendor/`），通过 `//go:embed all:frontend/dist` 直接嵌入二进制，**不依赖 Node/npm 构建步骤**。
- **版本注入**：版本变量位于 `main.Version`，编译参数使用 `-ldflags "-s -w -X main.Version=<tag>"`。
- **版本迭代规则（Tag 发版）**：版本号采用 `v<major>.<minor>.<patch>`，子版本号上限为 `10`，达到 `10` 后下次发版直接进位归零（例如 `v1.0.10` 发新版直接升为 `v1.1.0`，`v1.10.10` 发新版升为 `v2.0.0`）。

## 核心不变量
1. **并发加锁顺序**：`app.go` 中同时操作全局锁与单隧道锁时，必须严格遵守 `a.mu -> inst.mu`；禁止在持锁期间执行网络拨号、`Close()` 或 `runtime.EventsEmit`。
2. **敏感凭据安全**：`internal/config` 写入前必须深拷贝（`Clone()`）后再做 `enc:v1:` 加密，严禁污染内存中正在使用的明文副本。
3. **单实例互斥与自更新**：`main.go` 在启动 Wails 前通过 `singleinstance_guard.go`（`!bindings`）持有 `~/.hopsock/hopsock.lock`，而 `singleinstance_guard_bindings.go`（`bindings`）跳过抢锁以避免 `wails build` 生成绑定时被运行中实例阻塞；自更新 `update.go` 在 `cmd.Start()` 前必须先释放锁（`releaseInstanceLock()`），释放锁时不得删除锁文件以避免 POSIX inode 竞态。
4. **关闭拦截与配置兼容**：`beforeClose` / `RequestClose` 按 `close_action`（`""` / `"tray"` / `"quit"`）分流，真实退出前须置 `isQuitting=true`；扩展 `AppConfig` 字段须保证老配置缺省零值安全并同步更新 `Clone()` / `Normalize()`。
5. **前端双主题**：Tailwind CSS v4 使用 `@custom-variant dark (&:where(.dark, .dark *));`，新增 UI 须同时适配浅色与 `dark:` 样式。
6. **运行日志与底栏状态强制英文**：所有 Go 后端运行时错误/状态摘要、输出至底部运行日志面板的日志（`appendTunnelLog`、`appendGlobalLog`、`OnLog`/`onLog`、`LoadWarning` 等）以及界面最底部单行日志摘要栏（`statusBarText`、`footerDetailText`、`showStatusNotice` 与空日志就绪文案），必须统一使用简洁的标准英文与 `[INFO]` / `[WARN]` / `[ERROR]` 级别前缀，严禁输出中文日志或随界面语言变动；其余前端表单/按钮/弹窗文案、托盘菜单与系统文件对话框标题继续跟随 `zh` / `en` 语言设置。
7. **Git 忽略规则**：禁止提交 `build/bin/`、`frontend/wailsjs/` 与任何明文或密文 `hopsock.json`。

## 验证命令
```bash
go vet ./...
go test -v ./...
wails build -clean -ldflags "-s -w -X main.Version=dev"
```
