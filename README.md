<div align="center">

# HopSock

**[简体中文](README.md)** | **[English](README_EN.md)**

[![Release](https://img.shields.io/github/v/release/GitHub-hai/HopSock?style=flat-square&color=10b981)](https://github.com/GitHub-hai/HopSock/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square)](https://wails.io)
[![License](https://img.shields.io/badge/License-MIT-6366f1?style=flat-square)](LICENSE)

基于 **Go + Wails v2** 构建的轻量级桌面多级 SSH 跳板代理工具，专为内网穿透与 **Proxifier** 分流场景打造。

</div>

<div align="center">
  <img src="docs/assets/demo.gif" width="380" alt="HopSock 交互演示" />
</div>

<p align="center">
  <img src="docs/assets/preview-dark.png" width="340" alt="HopSock 深色主题界面" />
  &nbsp;&nbsp;
  <img src="docs/assets/preview-light.png" width="340" alt="HopSock 浅色主题界面" />
</p>

---

## 核心特性

- **多级 SSH 链式跳板**
  - 按顺序逐级嵌套建立 SSH 隧道（第 1 跳 → 第 2 跳 → ... → 第 N 跳），任一跳失败时自动逆序安全释放已建连接。
  - 每级跳板独立支持 **密码认证**（含 Keyboard-Interactive）与 **私钥认证**（支持加密私钥 Passphrase 及原生文件选择）。
  - 内置 `keepalive@openssh.com` 心跳保活（默认 15s 间隔 / 10s 超时 / 连续 3 次超时断开通知），有效防止中间防火墙静默断开连接。
  - **SSH 常用节点库**：支持手动收藏跳板节点、带关键词过滤的下拉快选回填（别名优先展示），并提供「SSH 跳板节点管理」弹框支持新建、编辑自定义别名及删除；修改已绑定节点后自动跨隧道联动同步所有关联跳板，凭据同样经 AES-256-GCM 加密存储。
  - **链式跳板拨测**：每张跳板卡片提供 **拨测** 按钮，从第 1 跳起逐级验证网络可达性与账号认证（8s 超时，不占用本地端口），实时返回总耗时或精准定位到具体出错跳数与原因。

- **多隧道并发与端口分流**
  - 支持同时创建并运行多条独立隧道，每条隧道可配置独立的本地监听地址（`127.0.0.1` 仅本机 / `0.0.0.0` 开放局域网）、监听端口与代理协议。
  - 原生支持 `Mixed`（单端口自动识别 HTTP / SOCKS5 / SOCKS4）、`SOCKS5`、`HTTP / HTTPS CONNECT` 与 `SOCKS4 / 4a`。
  - 顶部胶囊标签栏支持滚轮横向切换，下拉菜单支持列表快速定位与**按住拖拽排序**；启动时先绑定本地端口再建 SSH 链（SSH 失败自动回滚释放），支持 `127.0.0.1` 占用报错弹窗与 `0.0.0.0` 多网卡逐口部分监听（展示已监听/报错双列表弹窗）。
  - **单隧道脱敏导入导出**：一键导出不含密码、Passphrase、私钥路径及本机 ID 的单条隧道 JSON 便于团队分享；导入时二次兜底强制清空密码与私钥路径并自动新建激活标签。
  - **全局配置脱敏备份（导出全部 / 导入全部）**：在右上角设置菜单中提供全量配置备份与恢复，仅打包全部隧道与已存跳板库（排除语言、主题、窗口尺寸等本机偏好），强制清空所有 `password`、`passphrase`、`proxy_pass` 与 `key_path` 并保留 `saved_host_id` 跨隧道关联；两步式预览导入支持 **追加合并**（保留本机原有配置与密码并重映射 ID）与 **覆盖现有**（先安全断开运行中隧道并释放端口再替换），落盘前二次清空凭据与私钥路径并经 AES-256-GCM 加密持久化。

- **透明凭据安全加密**
  - 配置统一持久化在用户目录 `~/.hopsock/hopsock.json`（目录权限 `0700`、文件权限 `0600`，支持旧版单隧道配置自动迁移）。
  - 密码与私钥 Passphrase 在写入磁盘前基于本机设备指纹（`machineid` + SHA-256）派生密钥，自动通过 **AES-256-GCM**（`enc:v1:` 前缀）加密存储，内存中保留明文仅用于运行时连接，绝不回写污染。

- **轻量原生桌面体验**
  - `380 × 650` 深浅双主题毛玻璃无边框窗口（配高对比度双主题自定义滚动条），支持普通态自由缩放（受限于 `900 × 屏幕可用高`）与 `900px × 纵向满高` 最大化（支持顶栏拖动、双击还原、静默记忆窗口尺寸及托盘唤醒保持最大化）；底部运行日志统一输出标准英文（`[INFO]` / `[WARN]` / `[ERROR]`），前端基于原生 HTML5 + Tailwind CSS + Alpine.js 离线内嵌，零 Node 运行时依赖。
  - **延迟信号灯实时同步**：复用 KeepAlive 心跳计算最后一级跳板 RTT（`< 100ms` 翠绿 / `100~300ms` 琥珀黄 / `> 300ms` 玫瑰红呼吸灯），顶部标签圆点、隧道下拉列表与左下角状态灯实时同步变色，点击延迟徽章可立即重测。
  - **跨平台系统托盘与关闭行为控制**：支持 Windows、macOS、Linux 三端最小化保留在任务栏/程序坞；关闭窗口时支持在设置中配置 **每次询问 / 挂入后台 / 直接退出**（首次关闭弹窗询问并记住选择），挂入托盘后保持后台静默运行（Windows 支持左键单击托盘图标唤出窗口）。
  - **单实例进程互斥**：启动时通过 `~/.hopsock/hopsock.lock` 排他锁防止多开，检测到已有实例运行时立即弹出系统原生错误提示并退出，避免端口与配置冲突。
  - **自动检测与原地更新**：启动后静默检测 GitHub Releases 新版本（点击左上角版本号徽章可手动触发），Windows 与 Linux 支持弹窗一键下载进度展示、原地替换并自动重启。
  - **统一设置菜单（双语、双主题、关闭行为 & 配置备份）**：点击右上角齿轮图标展开设置下拉框，支持 **简体中文 / English** 实时切换（同步系统托盘菜单）、**自动（跟随系统）/ 浅色 / 深色** 三态主题切换、**关闭按钮行为**设置、已存节点管理入口及 **配置备份（导出全部 / 导入全部）**，并自动持久化至配置文件。

---

## 快速上手与典型场景

### 1. 下载安装

前往 [GitHub Releases](https://github.com/GitHub-hai/HopSock/releases/latest) 下载对应平台二进制产物：

| 平台 | 产物文件名 | 说明 |
| :--- | :--- | :--- |
| Windows (x64) | `hopsock-windows-amd64.exe` | 免安装单文件直接运行，内置 WebView2 加载器 |
| macOS (Universal) | `hopsock-macos-universal.zip` | 解压后运行 `HopSock.app` |
| Linux (x64) | `hopsock-linux-amd64.tar.gz` | 解压后运行 `hopsock` |

### 2. 配置多级跳板串联

1. 在顶部选择或新建一个隧道标签，设置备注名（例如 `生产环境`）、本地监听端口（如 `10808`）与代理协议（推荐 `Mixed`）。
2. 在 **SSH 跳板链** 中点击 **添加 SSH 跳板**，按穿透顺序依次填入每一跳的主机 IP、SSH 端口、用户名及密码或私钥路径（支持上下调整跳板顺序）。
3. 点击 **启动代理隧道**，状态栏变为翠绿色并显示 `延迟 ms` 后，即可通过 `127.0.0.1:10808` 访问目标内网资源。

### 3. 配合 Proxifier 按网段分流（典型场景）

当需要同时连接多个彼此隔离的内网时，可在 HopSock 中建立多条隧道并配合 Proxifier 实现自动分流：

1. 在 HopSock 中配置并同时启动多条隧道：
   - 隧道 A（办公内网）：`127.0.0.1:10808`（`SOCKS5` 或 `Mixed`）
   - 隧道 B（生产机房）：`127.0.0.1:10809`（`SOCKS5` 或 `Mixed`）
2. 在 **Proxifier → Proxy Servers** 中分别添加上述两个本地 `SOCKS5` 代理端口。
3. 在 **Proxifier → Proxification Rules** 中按目标网段配置分流规则：
   - 目标 `10.10.*.*` → 走代理 `127.0.0.1:10808`
   - 目标 `172.16.20.*` → 走代理 `127.0.0.1:10809`
   - 其余流量保持 `Direct` 直连，互不干扰。

---

## 目录结构

```text
├── main.go                    # Wails 应用入口、生命周期钩子与 Version/RepoURL 注入
├── app.go                     # 多隧道并发实例协调、PingTunnel 与前端绑定接口
├── tray.go                    # 系统托盘菜单与显隐/退出生命周期控制
├── tray_windows.go            # Windows 托盘图标嵌入与左键唤出实现
├── tray_darwin.go             # macOS 托盘图标嵌入与菜单适配
├── tray_linux.go              # Linux StatusNotifierItem 托盘适配
├── update.go                  # GitHub Releases 检测、下载进度推送与原地自更新
├── internal/
│   ├── config/                # ~/.hopsock/hopsock.json 读写、旧版迁移与 AES-256-GCM 加密
│   ├── singleinstance/        # 跨平台单实例文件锁（~/.hopsock/hopsock.lock）与原生错误弹窗
│   ├── sshchain/              # 多级 SSH 链式拨号、KeepAlive 心跳与 RTT 测量
│   └── proxy/                 # Mixed / SOCKS5 / SOCKS4 / HTTP 本地代理引擎
├── frontend/dist/             # 原生 HTML5 + Tailwind CSS v4 + Alpine.js v3（离线内置，含 i18n）
└── .github/workflows/         # GitHub Actions 三端自动构建与 Release 发布流水线
```

---

## 本地开发与构建

### 环境依赖

- **Go**：`1.27+`
- **Wails CLI v2**：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **前端构建**：无需 Node.js / npm（前端静态资源与 Tailwind/Alpine 离线库已内置于 `frontend/dist/` 并通过 `//go:embed` 打包）。
- **Linux 额外系统依赖**（Windows / macOS 无需）：
  ```bash
  sudo apt-get update
  sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev libayatana-appindicator3-dev
  ```

### 测试与编译

```bash
# 静态检查与单元测试
go vet ./...
go test -v ./...

# 本地编译（可自定义注入版本号）
wails build -clean -ldflags "-s -w -X main.Version=dev"
```

### 自动发版（GitHub Actions）

推送以 `v` 开头的版本标签（例如 `git tag v1.2.0 && git push origin v1.2.0`）将触发 [release.yml](.github/workflows/release.yml)，自动完成测试并构建发布 `windows/amd64`、`darwin/universal` 与 `linux/amd64` 三端产物。

---

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
