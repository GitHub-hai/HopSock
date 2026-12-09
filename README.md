# HopSock

基于 **Go + Wails v2** 的轻量级多级 SSH 跳板代理桌面工具，支持多隧道并发与按端口分流。

## 核心特性

- **多级 SSH 链式拨号**：逐级嵌套隧道连接，内置超时控制、`keepalive@openssh.com` 心跳保活与逆序安全断连。
- **多协议本地代理**：支持 `Mixed (HTTP+SOCKS5+SOCKS4 自动分流)`、`SOCKS5`、`HTTP/HTTPS CONNECT`、`SOCKS4/4a`。
- **多隧道并发与排序**：顶部标签栏横向滚轮切换 + 快捷下拉拖拽排序，独立启停与本地端口冲突检测，适配 Proxifier 等分流工具。
- **配置透明加密**：配置持久化于 `~/.hopsock/hopsock.json`（`0700` 目录 / `0600` 文件），自动迁移旧版配置，敏感密码与 Passphrase 使用设备绑定密钥 + AES-256-GCM（`enc:v1:`）加密存储。

## 目录结构

```text
├── main.go                 # Wails 应用入口与 Version 注入
├── app.go                  # 多隧道并发控制与前端绑定
├── internal/config/        # 配置读写、旧版迁移与 AES-256-GCM 加解密
├── internal/sshchain/      # 多级 SSH 链式拨号与心跳
├── internal/proxy/         # Mixed / SOCKS5 / SOCKS4 / HTTP 代理引擎
└── frontend/dist/          # 原生 HTML5 + Tailwind CSS + Alpine.js（离线内置）
```

## 本地构建与测试

```bash
go test ./...
wails build -clean -ldflags "-s -w -X main.Version=dev"
```

## 自动发版

推送 `v*` 标签（如 `git tag v1.0.0 && git push origin v1.0.0`）将触发 [GitHub Actions](.github/workflows/release.yml)，自动构建并发布 Windows、macOS (Universal) 与 Linux 三端产物。

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
