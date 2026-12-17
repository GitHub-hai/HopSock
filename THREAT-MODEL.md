# Threat model: HopSock
<!-- threat-model-format: 1 -->

## System
HopSock is a single-binary desktop multi-hop SSH proxy tool built with Go and Wails v2 (`frontend/dist/` embedded HTML5 + Tailwind CSS + Alpine.js).
End users run it locally on Windows, macOS, and Linux to chain SSH jump hosts and expose local Mixed (HTTP/SOCKS5/SOCKS4) proxy listeners for Proxifier or local clients.
Deployment default is single-user local desktop (`127.0.0.1`) with optional LAN exposure (`0.0.0.0`) (assumed).
Test files (`*_test.go`), local config (`~/.hopsock/`), and `build/bin/` do not ship in source control.

## Principals
- P1 Network Attacker / Rogue SSH Endpoint: Controls packets on untrusted networks (Wi-Fi/LAN) or compromised upstream SSH servers and GitHub update mirrors. Trusted for: nothing.
- P2 Local / LAN Proxy Client: Local processes (including browser pages on `127.0.0.1` via DNS Rebinding/cross-site requests) or hosts on the same LAN when bound to `0.0.0.0`. Controls: TCP connections, SOCKS4/SOCKS5/HTTP proxy frames. Trusted for: nothing unless authenticated via `ProxyAuth`.
- P3 Untrusted Export File Provider: Supplies `.json` tunnel configs imported by the user. Controls: JSON structure and field values in `ImportTunnel`. Trusted for: nothing.
- P4 Local Machine Co-Tenant User / Low-Privilege Process: Other processes running on the same OS host. Controls: local filesystem access outside `~/.hopsock` (if OS permissions allow). Trusted for: nothing (OS-enforced user file permissions apply).
- P5 Desktop Operator: The legitimate HopSock desktop user interacting with the Wails UI and system tray. Controls: UI inputs, tunnel configs, SSH credentials. Trusted for: operator-intended local configuration.

## Assets
- A1 SSH Credentials & Private Keys: Hop passwords, private key passphrases, local proxy passwords, and `~/.ssh/*` key files.
- A2 Private Intranet Reachability: Access to internal servers reachable only behind the multi-hop SSH chain.
- A3 Local Binary Integrity: The `hopsock` executable replaced during in-place self-update.
- A4 Config & Host Integrity: `~/.hopsock/hopsock.json` and `~/.hopsock/known_hosts`.

## Wanted
- W1 MITM or rogue SSH server intercepts hop credentials or proxy traffic (Where: S1) (assumed).
- W2 Untrusted or tampered self-update binary executes on the operator's machine (Where: S4) (assumed).
- W3 Unauthenticated LAN client or browser origin-form request pivots through the proxy into private intranets (Where: S2) (assumed).
- W4 Proxy resource exhaustion (goroutines/FDs/SSH channels) from unbounded client connections (Where: S2) (assumed).
- W5 Secret or sensitive local path leakage during config storage or tunnel export/import (Where: S3) (assumed).

## Not wanted
- N1 Compromise by an operator intentionally entering malicious host/key settings for their own SSH session.
  Reason: Operator-configured local tool; P5 is trusted for their own target hosts. Source: System design.
- N2 Full protection of stored secrets against an attacker who already has arbitrary code execution under the same OS user account.
  Reason: Accepted desktop threat boundary without OS keychain migration. Source: Security review baseline.

## Validation
- V1 A finding must trace a concrete untrusted principal input across a code boundary to an affected asset or unintended behavior, citing exact file paths and symbol names.
- V2 Verify backend security invariants offline using `GOTOOLCHAIN=local GOPROXY=off go test -v ./...` and `go vet ./...`.

## Surfaces
### S1 Multi-Hop SSH Dialer & TOFU Host Key Verification
- paths: `internal/sshchain/*.go`
- reached by: P1, P5
- input: Remote SSH server host key, handshake frames, keepalive responses, and operator-supplied `HopConfig`.
- invariants:
  - I1 Every hop verifies the server host key against `~/.hopsock/known_hosts` via TOFU and aborts on key mismatch. Operator-approved coexist (`append`) or `replace` updates use one-time backend-cached confirmation tokens (`ResolveHostKeyMismatch`) without exposing raw key material to untrusted callers, and `~/.hopsock/known_hosts` entries can be inspected/removed via `ListKnownHosts` / `DeleteKnownHost`. Enforced: `internal/sshchain/knownhosts.go` `NewTOFUHostKeyCallback` / `AppendKnownHostKey` / `ReplaceKnownHostKey`, `internal/sshchain/chain.go` `Connect` / `ProbeWithLogReason`, `app.go` `ResolveHostKeyMismatch`.
  - I2 Failed or cancelled multi-hop connections close all established `ssh.Client` and raw connections in reverse order. Enforced: `internal/sshchain/chain.go` `closeHopsReverse`.
  - I3 Dial and handshake phases enforce bounded timeouts (`DialTimeout`, `handshakeSSH`). Enforced: `internal/sshchain/chain.go` `handshakeSSH`.
- sinks: `ssh.NewClientConn`, `client.Dial`.

### S2 Local Multi-Protocol Proxy Engine
- paths: `internal/proxy/*.go`
- reached by: P2
- input: TCP connections, SOCKS5/SOCKS4 headers, HTTP request lines, `Proxy-Authorization` headers.
- invariants:
  - I4 Origin-form HTTP requests lacking an absolute URI (`!r.URL.IsAbs()`) are rejected with `400 Bad Request`. Enforced: `internal/proxy/http.go` `handleHTTPForward`.
  - I5 When `ProxyAuth.Enabled()` is true, SOCKS5 enforces RFC 1929 user/pass (`0x02`), HTTP enforces Basic `Proxy-Authorization` with constant-time compare, and SOCKS4 is rejected. Enforced: `internal/proxy/server.go` `ProxyAuth.Match`, `internal/proxy/socks5.go` `verifySOCKS5UserPass`, `internal/proxy/http.go` `checkHTTPProxyAuth`, `internal/proxy/socks4.go` `handleSOCKS4`.
  - I6 Concurrent accepted proxy connections are bounded by `connSem` (default 512) and HTTP idle/header limits are enforced. Enforced: `internal/proxy/server.go` `StartWithOptions` / `acceptLoop`.
- sinks: `dial` (`sshchain.Chain.DialContext`), `http.Transport.RoundTrip`, `relay`.

### S3 Configuration Persistence, Encryption & Sanitized Export/Import
- paths: `internal/config/*.go`, `internal/singleinstance/*.go`
- reached by: P3, P4, P5
- input: `~/.hopsock/hopsock.json`, legacy configs, imported `.json` tunnel files, `AppConfig` from frontend RPC.
- invariants:
  - I7 Passwords, passphrases, and `proxy_pass` are AES-256-GCM encrypted (`enc:v1:`) on a deep clone before atomic temp-file write (`0700` dir / `0600` file) without weak hostname/home fallback. Enforced: `internal/config/config.go` `SaveToFile` and `internal/config/crypto.go` `deriveMachineKey` / `EncryptSecret`.
  - I8 Single-tunnel and global backup exports strip `password`, `passphrase`, `key_path`, and `proxy_pass` (single-tunnel also strips internal IDs); imports enforce clearing them again before persistence. Enforced: `internal/config/export.go` `BuildExportPayload` / `ParseImportPayload` / `BuildGlobalExportPayload` / `ParseGlobalImportPayload` / `MergeGlobalImport` / `OverwriteGlobalImport`.
- sinks: `os.WriteFile`, `os.Rename`, `json.Unmarshal`.

### S4 Auto-Updater, Wails Desktop Bridge & Release Pipeline
- paths: `app.go`, `update.go`, `tray*.go`, `main.go`, `singleinstance_guard*.go`, `frontend/dist/index.html`, `frontend/dist/assets/app.js`, `.github/workflows/release.yml`
- reached by: P1, P2, P5
- input: GitHub Releases API JSON, downloaded release binaries, `SHA256SUMS.txt`, Wails frontend RPC calls.
- invariants:
  - I9 `ApplyUpdate` uses only backend-cached URLs from trusted GitHub hosts (re-checked on redirects) and verifies binary SHA-256 against `SHA256SUMS.txt` before replacing the executable. Enforced: `update.go` `validateUpdateDownloadURL` / `newUpdateHTTPClient` / `verifyFileSHA256` / `ApplyUpdate`.
  - I10 Release `HTMLURL` is restricted to `https://github.com/<owner>/<repo>/...` before `BrowserOpenURL`. Enforced: `update.go` `validateReleaseHTMLURL`.
  - I11 Frontend templates render untrusted strings solely via `x-text` (no `x-html`/`innerHTML`/`eval`). Enforced: `frontend/dist/index.html`.
  - I12 CI `build` jobs run with `contents: read`; only `release` holds `contents: write`. Enforced: `.github/workflows/release.yml`.
- sinks: `exec.Command`, `os.Rename`, `runtime.BrowserOpenURL`.

## Global invariants
- G1 Concurrent locking between `App` and `TunnelInstance` strictly follows `a.mu -> inst.mu` without holding locks during network I/O or `EventsEmit`. Enforced: `app.go`.
- G2 Runtime log panel messages are standardized in English with `[INFO]` / `[WARN]` / `[ERROR]` prefixes. Enforced: `app.go` `formatLogLine`.
