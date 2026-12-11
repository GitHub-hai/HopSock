<div align="center">

# HopSock

**[简体中文](README.md)** | **[English](README_EN.md)**

[![Release](https://img.shields.io/github/v/release/GitHub-hai/HopSock?style=flat-square&color=10b981)](https://github.com/GitHub-hai/HopSock/releases/latest)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](go.mod)
[![Wails](https://img.shields.io/badge/Wails-v2-DF0000?style=flat-square)](https://wails.io)
[![License](https://img.shields.io/badge/License-MIT-6366f1?style=flat-square)](LICENSE)

A lightweight desktop multi-hop SSH proxy tool built with **Go + Wails v2**, purpose-built for intranet traversal and **Proxifier** traffic routing.

</div>

<div align="center">
  <img src="docs/assets/demo.gif" width="380" alt="HopSock Interactive Demo" />
</div>

<p align="center">
  <img src="docs/assets/preview-dark.png" width="340" alt="HopSock Dark Theme Preview" />
  &nbsp;&nbsp;
  <img src="docs/assets/preview-light.png" width="340" alt="HopSock Light Theme Preview" />
</p>

---

## Key Features

- **Multi-Hop SSH Chaining**
  - Sequentially nests SSH tunnels (`Hop 1 → Hop 2 → ... → Hop N`), automatically tearing down established hops in reverse order if any hop fails.
  - Each hop independently supports **Password** (including Keyboard-Interactive) and **Private Key** authentication (with encrypted key Passphrase and native file picker).
  - Built-in `keepalive@openssh.com` heartbeats (default: 15s interval, 10s timeout, 3 missed probes threshold) to keep connections alive behind idle-timeout firewalls.
  - **Saved SSH Node Library**: Bookmark reusable hop nodes, quick-fill via a searchable dropdown (alias-first display), and manage nodes (create, edit custom aliases, delete) in a dedicated modal; updating a linked node automatically syncs all referencing hops across tunnels with AES-256-GCM encrypted credentials.
  - **Chained Hop Connectivity Probe**: Each hop card includes a **Test** button that sequentially verifies reachability and authentication from Hop #1 up to the target hop (8s timeout per hop, zero local port usage), displaying total RTT or pinpointing the exact failing hop and cause.

- **Concurrent Multi-Tunnel & Port Routing**
  - Create and run multiple isolated tunnels simultaneously, each with its own listen address (`127.0.0.1` localhost-only or `0.0.0.0` LAN-exposed), local port, and proxy protocol.
  - Supports `Mixed` (auto-detects HTTP / SOCKS5 / SOCKS4 on a single port), `SOCKS5`, `HTTP / HTTPS CONNECT`, and `SOCKS4 / 4a`.
  - Horizontal wheel-scrollable tab bar, quick dropdown with **drag-to-reorder**, and independent start/stop controls; binds local ports before dialing SSH (auto-rollback on SSH failure), with conflict error dialogs for `127.0.0.1` and per-interface partial binding (`0.0.0.0`) showing succeeded/failed lists.
  - **Sanitized Tunnel Import / Export**: Export a single tunnel as JSON with passwords, passphrases, private key paths, and internal IDs stripped for safe sharing; importing enforces clearing passwords and key paths and activates a new tunnel tab.
  - **Sanitized Full Config Backup (Export All / Import All)**: Back up and restore all tunnels and saved nodes from the Settings menu (excluding local UI/window preferences), stripping all `password`, `passphrase`, `proxy_pass`, and `key_path` fields while preserving `saved_host_id` linkage across tunnels; two-step preview import supports **Append & Merge** (preserves existing local configs/passwords and remaps IDs) and **Overwrite Existing** (safely disconnects running tunnels and releases ports before replacing), with secondary sanitization prior to AES-256-GCM persistence.

- **Transparent Credential Encryption**
  - Configuration is persisted in `~/.hopsock/hopsock.json` (`0700` directory / `0600` file), with automatic migration from legacy single-tunnel configs.
  - Passwords and private key passphrases are encrypted at rest with **AES-256-GCM** (`enc:v1:` prefix) using a key derived from the local machine fingerprint (`machineid` + SHA-256), without mutating in-memory plaintext copies.

- **Lightweight Native Desktop Experience**
  - Compact `380 × 650` dual-theme glassmorphic frameless window (with high-contrast theme-aware scrollbars), supporting resizable normal bounds (clamped to `900 × screen work-area height`) and `900px × full-height` maximize (draggable header, double-click restore, silent geometry persistence, and tray wakeup preservation); runtime logs are standardized in English (`[INFO]` / `[WARN]` / `[ERROR]`), powered by offline-bundled HTML5 + Tailwind CSS + Alpine.js with zero Node.js runtime dependency.
  - **Synced RTT Latency & Status Indicators**: Reuses KeepAlive heartbeats to measure last-hop RTT (`< 100ms` emerald / `100–300ms` amber / `> 300ms` rose pulsing dots), syncing tab indicators, dropdown dots, and the bottom-left status dot in real time; click the badge to ping immediately.
  - **Cross-Platform System Tray & Close Action**: Standard OS minimize keeps the window in the taskbar/Dock; closing the window can be configured as **Ask / Minimize to Tray / Quit** (prompts on first close and remembers the choice), keeping tunnels running silently in the background (Windows supports left-click tray restore).
  - **Single-Instance Lock**: Acquires `~/.hopsock/hopsock.lock` on startup to prevent duplicate instances, showing a native OS error alert if HopSock is already running.
  - **Auto-Update Check & In-Place Updater**: Silently checks GitHub Releases on startup (or click the top-left version badge anytime); Windows and Linux support one-click download with live progress, in-place binary replacement, and automatic restart.
  - **Unified Settings Menu (Bilingual, Themes, Close Action & Backup)**: Click the top-right gear icon to switch **简体中文 / English** (synced with the tray menu), **Auto (Follow System) / Light / Dark** themes, **Close Action**, open the Saved Nodes manager, and access **Backup (Export All / Import All)** with instant persistence.

---

## Quick Start & Typical Workflow

### 1. Download & Run

Grab the prebuilt binary for your platform from [GitHub Releases](https://github.com/GitHub-hai/HopSock/releases/latest):

| Platform | Asset | Notes |
| :--- | :--- | :--- |
| Windows (x64) | `hopsock-windows-amd64.exe` | Portable single executable with built-in WebView2 loader |
| macOS (Universal) | `hopsock-macos-universal.zip` | Unzip and launch `HopSock.app` |
| Linux (x64) | `hopsock-linux-amd64.tar.gz` | Extract and run `./hopsock` |

### 2. Configure a Multi-Hop Chain

1. Select or create a tunnel tab at the top, set an optional label (e.g. `Production`), local listen port (e.g. `10808`), and protocol (`Mixed` recommended).
2. Click **Add SSH Hop** under **SSH Hop Chain** and fill in host, SSH port, username, and password or private key path in traversal order (reorder hops anytime with the up/down arrows).
3. Click **Start Proxy Tunnel**. Once the status bar turns emerald and shows the RTT badge, point your client to `127.0.0.1:10808`.

### 3. Subnet Routing with Proxifier (Typical Scenario)

When accessing multiple isolated private networks simultaneously, run multiple tunnels in HopSock and route traffic by subnet in Proxifier:

1. Start two tunnels concurrently in HopSock:
   - Tunnel A (Office Intranet): `127.0.0.1:10808` (`SOCKS5` or `Mixed`)
   - Tunnel B (Production DC): `127.0.0.1:10809` (`SOCKS5` or `Mixed`)
2. Add both local `SOCKS5` endpoints in **Proxifier → Proxy Servers**.
3. Define subnet rules in **Proxifier → Proxification Rules**:
   - Target `10.10.*.*` → Route via `127.0.0.1:10808`
   - Target `172.16.20.*` → Route via `127.0.0.1:10809`
   - Keep all other traffic on `Direct`.

---

## Project Structure

```text
├── main.go                    # Wails entrypoint, lifecycle hooks & Version/RepoURL ldflags
├── app.go                     # Multi-tunnel concurrency coordinator, PingTunnel & frontend bindings
├── tray.go                    # System tray menu & window hide/restore/quit lifecycle
├── tray_windows.go            # Windows embedded .ico tray & left-click restore
├── tray_darwin.go             # macOS embedded .png tray & menu setup
├── tray_linux.go              # Linux StatusNotifierItem tray integration
├── update.go                  # GitHub Releases check, progress events & self-updater
├── internal/
│   ├── config/                # ~/.hopsock/hopsock.json storage, migration & AES-256-GCM encryption
│   ├── singleinstance/        # Cross-platform single-instance lock (~/.hopsock/hopsock.lock) & native alerts
│   ├── sshchain/              # Multi-hop SSH dialer, KeepAlive heartbeat & RTT measurement
│   └── proxy/                 # Mixed / SOCKS5 / SOCKS4 / HTTP local proxy engine
├── frontend/dist/             # Offline HTML5 + Tailwind CSS v4 + Alpine.js v3 (with ZH/EN i18n)
└── .github/workflows/         # GitHub Actions cross-platform build & Release workflow
```

---

## Local Development & Build

### Prerequisites

- **Go**: `1.27+`
- **Wails CLI v2**:
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
- **Frontend**: No Node.js / npm required (all frontend assets and vendor scripts are bundled offline in `frontend/dist/` via `//go:embed`).
- **Linux System Libraries** (not required on Windows / macOS):
  ```bash
  sudo apt-get update
  sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.0-dev libayatana-appindicator3-dev
  ```

### Test & Build

```bash
# Run vet and unit tests
go vet ./...
go test -v ./...

# Build executable (with optional version injection)
wails build -clean -ldflags "-s -w -X main.Version=dev"
```

### Automated Releases (GitHub Actions)

Pushing a `v*` tag (e.g. `git tag v1.2.0 && git push origin v1.2.0`) triggers [release.yml](.github/workflows/release.yml) to run tests and publish binaries for `windows/amd64`, `darwin/universal`, and `linux/amd64`.

---

## License

Released under the [MIT License](LICENSE).
