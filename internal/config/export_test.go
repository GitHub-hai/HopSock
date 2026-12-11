package config

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestBuildExportPayloadSanitizesSecretsAndIDs(t *testing.T) {
	tun := TunnelConfig{
		ID:         "internal-tun-1",
		Name:       "生产跳板",
		ListenAddr: "0.0.0.0",
		ListenPort: 1088,
		Protocol:   ProtoSOCKS5,
		Hops: []HopConfig{
			{
				ID:          "hop-internal-1",
				SavedHostID: "saved-host-99",
				Host:        "bastion.example.com",
				Port:        2222,
				Username:    "ops",
				AuthType:    AuthPassword,
				Password:    "super-secret-password",
			},
			{
				ID:          "hop-internal-2",
				SavedHostID: "saved-host-100",
				Host:        "10.0.0.5",
				Port:        22,
				Username:    "root",
				AuthType:    AuthKey,
				KeyPath:     "~/.ssh/id_ed25519",
				Passphrase:  "key-passphrase",
			},
		},
	}

	raw, err := BuildExportPayload(tun)
	if err != nil {
		t.Fatalf("BuildExportPayload failed: %v", err)
	}
	text := string(raw)
	if strings.Contains(text, "super-secret-password") || strings.Contains(text, "key-passphrase") {
		t.Fatalf("export payload leaked secrets: %s", text)
	}
	if strings.Contains(text, "saved_host_id") || strings.Contains(text, "internal-tun-1") || strings.Contains(text, "hop-internal-1") {
		t.Fatalf("export payload leaked internal IDs: %s", text)
	}

	var doc TunnelExportFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal exported json: %v", err)
	}
	if doc.App != ExportAppName || doc.Version != ExportVersion {
		t.Fatalf("unexpected header: %+v", doc)
	}
	if doc.Tunnel.ListenPort != 1088 || len(doc.Tunnel.Hops) != 2 {
		t.Fatalf("unexpected tunnel fields: %+v", doc.Tunnel)
	}
	if doc.Tunnel.Hops[0].Password != "" || doc.Tunnel.Hops[1].Passphrase != "" || doc.Tunnel.Hops[1].KeyPath != "" {
		t.Fatalf("expected empty secrets and key_path in exported hops: %+v", doc.Tunnel.Hops)
	}
}

func TestParseImportPayloadValidatesAndDoubleClearsSecrets(t *testing.T) {
	// 即使导入文件被手工填入了明文密码，二次兜底也必须强制清空
	raw := []byte(`{
  "app": "hopsock",
  "version": 1,
  "tunnel": {
    "name": "导入测试",
    "listen_addr": "127.0.0.1",
    "listen_port": 1099,
    "protocol": "mixed",
    "hops": [
      {
        "host": "1.2.3.4",
        "port": 22,
        "username": "ubuntu",
        "auth_type": "key",
        "password": "injected-password",
        "key_path": "~/.ssh/id_ed25519",
        "passphrase": "injected-passphrase"
      }
    ]
  }
}`)

	tun, hasPwd, err := ParseImportPayload(raw)
	if err != nil {
		t.Fatalf("ParseImportPayload failed: %v", err)
	}
	if hasPwd {
		t.Fatalf("expected hasPasswordAuth=false for key auth")
	}
	if tun.ID == "" || tun.Hops[0].ID == "" || tun.Hops[0].SavedHostID != "" {
		t.Fatalf("unexpected IDs on imported tunnel: %+v", tun)
	}
	if tun.Hops[0].Password != "" || tun.Hops[0].Passphrase != "" || tun.Hops[0].KeyPath != "" {
		t.Fatalf("expected imported secrets and key_path cleared, got pw=%q pp=%q kp=%q", tun.Hops[0].Password, tun.Hops[0].Passphrase, tun.Hops[0].KeyPath)
	}

	// 非法文件应报错
	if _, _, err := ParseImportPayload([]byte(`{"app":"other","version":1}`)); err == nil {
		t.Fatalf("expected invalid app error")
	}
	// 全局备份文件走单页导入应给出明确提示
	if _, _, err := ParseImportPayload([]byte(`{"app":"hopsock","scope":"all","version":1,"tunnels":[],"saved_hosts":[]}`)); err == nil || !strings.Contains(err.Error(), "global backup") {
		t.Fatalf("expected global backup guidance error, got %v", err)
	}
}

func TestBuildGlobalExportPayloadSanitizesSecretsAndExcludesPrefs(t *testing.T) {
	cfg := AppConfig{
		Language:        LangEN,
		Theme:           ThemeDark,
		CloseAction:     CloseActionTray,
		WindowWidth:     720,
		WindowHeight:    840,
		WindowMaximized: true,
		ActiveID:        "tun-1",
		SavedHosts: []SavedHost{
			{
				ID:         "sh-1",
				Alias:      "HK Bastion",
				Host:       "hk.example.com",
				Port:       2222,
				User:       "ops",
				AuthType:   AuthKey,
				Password:   "enc:v1:ciphertext-host-pw",
				KeyPath:    `C:\Users\alice\.ssh\id_ed25519`,
				Passphrase: "host-passphrase-secret",
			},
		},
		Tunnels: []TunnelConfig{
			{
				ID:         "tun-1",
				Name:       "Prod Tunnel",
				ListenAddr: "0.0.0.0",
				ListenPort: 10808,
				Protocol:   ProtoMixed,
				ProxyUser:  "proxyuser",
				ProxyPass:  "proxy-secret-pw",
				Hops: []HopConfig{
					{
						ID:          "hop-1",
						SavedHostID: "sh-1",
						Host:        "hk.example.com",
						Port:        2222,
						Username:    "ops",
						AuthType:    AuthKey,
						Password:    "hop-plaintext-pw",
						KeyPath:     "/home/ops/.ssh/id_rsa",
						Passphrase:  "hop-passphrase-pw",
					},
				},
			},
		},
	}

	raw, err := BuildGlobalExportPayload(cfg)
	if err != nil {
		t.Fatalf("BuildGlobalExportPayload failed: %v", err)
	}
	text := string(raw)

	// 不得包含任何明文或密文密码及本机私钥路径
	for _, secret := range []string{"enc:v1:", "ciphertext-host-pw", "host-passphrase-secret", "proxy-secret-pw", "hop-plaintext-pw", "hop-passphrase-pw", `id_ed25519`, `/home/ops/.ssh/id_rsa`} {
		if strings.Contains(text, secret) {
			t.Fatalf("global export leaked secret %q: %s", secret, text)
		}
	}
	// 不得包含本机外观/窗口偏好
	for _, prefKey := range []string{`"theme"`, `"language"`, `"close_action"`, `"window_width"`, `"window_height"`, `"window_maximized"`, `"active_id"`} {
		if strings.Contains(text, prefKey) {
			t.Fatalf("global export should exclude local preference %s: %s", prefKey, text)
		}
	}

	// 验证原内存配置明文与私钥路径未被污染
	if cfg.SavedHosts[0].Password != "enc:v1:ciphertext-host-pw" || cfg.SavedHosts[0].KeyPath != `C:\Users\alice\.ssh\id_ed25519` || cfg.Tunnels[0].Hops[0].Password != "hop-plaintext-pw" || cfg.Tunnels[0].Hops[0].KeyPath != "/home/ops/.ssh/id_rsa" || cfg.Tunnels[0].ProxyPass != "proxy-secret-pw" {
		t.Fatalf("BuildGlobalExportPayload mutated in-memory cfg")
	}

	var doc GlobalExportFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("unmarshal global export: %v", err)
	}
	if doc.App != ExportAppName || doc.Scope != ExportScopeAll || doc.Version != ExportVersion {
		t.Fatalf("unexpected header: %+v", doc)
	}
	if _, err := time.Parse(time.RFC3339, doc.ExportedAt); err != nil {
		t.Fatalf("expected RFC3339 exported_at, got %q: %v", doc.ExportedAt, err)
	}
	if len(doc.Tunnels) != 1 || len(doc.SavedHosts) != 1 {
		t.Fatalf("unexpected counts: tunnels=%d hosts=%d", len(doc.Tunnels), len(doc.SavedHosts))
	}
	if doc.Tunnels[0].Hops[0].SavedHostID != "sh-1" || doc.SavedHosts[0].ID != "sh-1" {
		t.Fatalf("expected saved_host_id linkage preserved, got hop=%+v host=%+v", doc.Tunnels[0].Hops[0], doc.SavedHosts[0])
	}
	if doc.Tunnels[0].ProxyPass != "" || doc.Tunnels[0].Hops[0].Password != "" || doc.Tunnels[0].Hops[0].KeyPath != "" || doc.Tunnels[0].Hops[0].Passphrase != "" || doc.SavedHosts[0].Password != "" || doc.SavedHosts[0].KeyPath != "" || doc.SavedHosts[0].Passphrase != "" {
		t.Fatalf("expected all passwords and key paths cleared in exported struct")
	}
}

func TestParseGlobalImportPayloadValidationAndDoubleClear(t *testing.T) {
	// 单页隧道文件误入全局导入时应返回明确错误
	singleTunnelJSON := []byte(`{"app":"hopsock","version":1,"tunnel":{"name":"t","listen_addr":"127.0.0.1","listen_port":10808,"protocol":"mixed","hops":[{"host":"1.2.3.4","port":22,"username":"root","auth_type":"password"}]}}`)
	if _, err := ParseGlobalImportPayload(singleTunnelJSON); err == nil || !strings.Contains(err.Error(), "single-tunnel") {
		t.Fatalf("expected single-tunnel guidance error, got %v", err)
	}
	if _, err := ParseGlobalImportPayload([]byte(`{invalid`)); err == nil {
		t.Fatalf("expected invalid JSON error")
	}
	if _, err := ParseGlobalImportPayload([]byte(`{"app":"other","scope":"all","version":1,"tunnels":[]}`)); err == nil {
		t.Fatalf("expected invalid app error")
	}
	if _, err := ParseGlobalImportPayload([]byte(`{"app":"hopsock","scope":"single","version":1,"tunnels":[]}`)); err == nil {
		t.Fatalf("expected invalid scope error")
	}

	// 即使备份 JSON 中被手工注入了密码与私钥路径，ParseGlobalImportPayload 也必须强制清空
	injectedJSON := []byte(`{
  "app": "hopsock",
  "scope": "all",
  "version": 1,
  "exported_at": "2026-12-11T10:00:00Z",
  "saved_hosts": [
    {"id": "h1", "alias": "Node1", "host": "10.0.0.1", "port": 22, "user": "ops", "auth_type": "key", "password": "injected-host-pw", "key_path": "~/.ssh/id_ed25519", "passphrase": "injected-host-pp"}
  ],
  "tunnels": [
    {"id": "t1", "name": "Tun1", "listenAddr": "127.0.0.1", "listenPort": 10809, "protocol": "mixed", "proxy_pass": "injected-proxy-pw", "hops": [{"id": "hop1", "saved_host_id": "h1", "host": "10.0.0.1", "port": 22, "username": "ops", "authType": "key", "password": "injected-hop-pw", "keyPath": "~/.ssh/id_rsa", "passphrase": "injected-hop-pp"}]}
  ]
}`)
	parsed, err := ParseGlobalImportPayload(injectedJSON)
	if err != nil {
		t.Fatalf("ParseGlobalImportPayload failed: %v", err)
	}
	if parsed.SavedHosts[0].Password != "" || parsed.SavedHosts[0].KeyPath != "" || parsed.SavedHosts[0].Passphrase != "" {
		t.Fatalf("expected saved_host secrets and key_path cleared, got %+v", parsed.SavedHosts[0])
	}
	if parsed.Tunnels[0].ProxyPass != "" || parsed.Tunnels[0].Hops[0].Password != "" || parsed.Tunnels[0].Hops[0].KeyPath != "" || parsed.Tunnels[0].Hops[0].Passphrase != "" {
		t.Fatalf("expected tunnel secrets and key_path cleared, got %+v", parsed.Tunnels[0])
	}
}

func TestMergeGlobalImportPreservesLocalAndRemapsHostIDs(t *testing.T) {
	current := AppConfig{
		Language:    LangEN,
		Theme:       ThemeDark,
		CloseAction: CloseActionTray,
		ActiveID:    "t-local",
		SavedHosts: []SavedHost{
			{ID: "sh-1", Alias: "LocalHost", Host: "local.example.com", Port: 22, User: "root", AuthType: AuthKey, Password: "local-host-secret", KeyPath: "/local/.ssh/id_ed25519"},
		},
		Tunnels: []TunnelConfig{
			{
				ID:         "t-local",
				Name:       "Local",
				ListenAddr: "127.0.0.1",
				ListenPort: 10808,
				Protocol:   ProtoMixed,
				ProxyPass:  "local-proxy-secret",
				Hops: []HopConfig{
					{ID: "h-local", SavedHostID: "sh-1", Host: "local.example.com", Port: 22, Username: "root", AuthType: AuthKey, Password: "local-hop-secret", KeyPath: "/local/.ssh/id_ed25519"},
				},
			},
		},
	}

	imported := GlobalExportFile{
		App:     ExportAppName,
		Scope:   ExportScopeAll,
		Version: ExportVersion,
		SavedHosts: []SavedHost{
			// 故意使用与本地冲突的 ID "sh-1" 验证重映射隔离
			{ID: "sh-1", Alias: "ImportedHost", Host: "imp.example.com", Port: 2222, User: "ubuntu", AuthType: AuthKey, Password: "leaked", KeyPath: "/remote/.ssh/id_rsa"},
		},
		Tunnels: []TunnelConfig{
			{
				ID:         "t-local",
				Name:       "Imported1",
				ListenAddr: "127.0.0.1",
				ListenPort: 10809,
				Protocol:   ProtoSOCKS5,
				ProxyPass:  "leaked-proxy",
				Hops: []HopConfig{
					{ID: "h1", SavedHostID: "sh-1", Host: "imp.example.com", Port: 2222, Username: "ubuntu", AuthType: AuthKey, Password: "leaked-hop", KeyPath: "/remote/.ssh/id_rsa"},
					{ID: "h2", SavedHostID: "non-existent-host", Host: "10.0.0.9", Port: 22, Username: "root", AuthType: AuthPassword},
				},
			},
		},
	}

	merged := MergeGlobalImport(current, imported)

	if merged.ActiveID != "t-local" || merged.Theme != ThemeDark || merged.Language != LangEN {
		t.Fatalf("expected local active_id and preferences preserved, got active=%q theme=%q lang=%q", merged.ActiveID, merged.Theme, merged.Language)
	}
	if len(merged.SavedHosts) != 2 || len(merged.Tunnels) != 2 {
		t.Fatalf("expected 2 saved_hosts and 2 tunnels after merge, got hosts=%d tunnels=%d", len(merged.SavedHosts), len(merged.Tunnels))
	}
	// 本地密码、私钥路径与 ID 完好无损
	if merged.SavedHosts[0].ID != "sh-1" || merged.SavedHosts[0].Password != "local-host-secret" || merged.SavedHosts[0].KeyPath != "/local/.ssh/id_ed25519" {
		t.Fatalf("local saved_host was altered: %+v", merged.SavedHosts[0])
	}
	if merged.Tunnels[0].ProxyPass != "local-proxy-secret" || merged.Tunnels[0].Hops[0].Password != "local-hop-secret" || merged.Tunnels[0].Hops[0].KeyPath != "/local/.ssh/id_ed25519" {
		t.Fatalf("local tunnel secrets were altered: %+v", merged.Tunnels[0])
	}

	// 导入的 host 与 tunnel 均获得新唯一 ID 且关联正确重映射，悬空 ID 已清空，密码与私钥路径均为空
	impHost := merged.SavedHosts[1]
	impTun := merged.Tunnels[1]
	if impHost.ID == "" || impHost.ID == "sh-1" || impHost.Password != "" || impHost.KeyPath != "" {
		t.Fatalf("unexpected imported host after merge: %+v", impHost)
	}
	if impTun.ID == "" || impTun.ID == "t-local" || impTun.ProxyPass != "" {
		t.Fatalf("unexpected imported tunnel after merge: %+v", impTun)
	}
	if impTun.Hops[0].SavedHostID != impHost.ID || impTun.Hops[0].Password != "" || impTun.Hops[0].KeyPath != "" {
		t.Fatalf("expected hop[0].SavedHostID remapped to %q with empty password and key_path, got %+v", impHost.ID, impTun.Hops[0])
	}
	if impTun.Hops[1].SavedHostID != "" {
		t.Fatalf("expected dangling SavedHostID cleared, got %q", impTun.Hops[1].SavedHostID)
	}
}

func TestOverwriteGlobalImportReplacesDataAndHandlesEmptyTunnels(t *testing.T) {
	current := AppConfig{
		Language:        LangEN,
		Theme:           ThemeLight,
		CloseAction:     CloseActionQuit,
		WindowWidth:     640,
		WindowHeight:    780,
		WindowMaximized: true,
		ActiveID:        "old-tun",
		SavedHosts:      []SavedHost{{ID: "old-sh", Host: "old.example.com", Password: "old"}},
		Tunnels:         []TunnelConfig{{ID: "old-tun", Name: "Old", ListenPort: 10808, Hops: []HopConfig{{ID: "h", Host: "old"}}}},
	}

	// 1. 正常覆盖：重置 active_id 为第一条导入隧道，保留本机外观偏好，二次清空密码
	replaced := OverwriteGlobalImport(current, GlobalExportFile{
		App:     ExportAppName,
		Scope:   ExportScopeAll,
		Version: ExportVersion,
		SavedHosts: []SavedHost{
			{ID: "new-sh", Alias: "NewHost", Host: "new.example.com", Port: 22, User: "ops", AuthType: AuthKey, Password: "injected", KeyPath: "/tmp/id_ed25519"},
		},
		Tunnels: []TunnelConfig{
			{ID: "new-t1", Name: "First", ListenPort: 10901, Hops: []HopConfig{{ID: "nh1", SavedHostID: "new-sh", Host: "new.example.com", AuthType: AuthKey, Password: "injected", KeyPath: "/tmp/id_ed25519"}}},
			{ID: "new-t2", Name: "Second", ListenPort: 10902, Hops: []HopConfig{{ID: "nh2", Host: "10.0.0.2"}}},
		},
	})

	if replaced.ActiveID != "new-t1" || len(replaced.Tunnels) != 2 || len(replaced.SavedHosts) != 1 {
		t.Fatalf("unexpected overwrite result: active=%q tunnels=%d hosts=%d", replaced.ActiveID, len(replaced.Tunnels), len(replaced.SavedHosts))
	}
	if replaced.Language != LangEN || replaced.Theme != ThemeLight || replaced.CloseAction != CloseActionQuit || replaced.WindowWidth != 640 || !replaced.WindowMaximized {
		t.Fatalf("overwrite altered local preferences: %+v", replaced)
	}
	if replaced.SavedHosts[0].Password != "" || replaced.SavedHosts[0].KeyPath != "" || replaced.Tunnels[0].Hops[0].Password != "" || replaced.Tunnels[0].Hops[0].KeyPath != "" {
		t.Fatalf("overwrite failed to double-clear passwords and key_path")
	}

	// 2. 空隧道列表兜底为默认空隧道，同时保留导入的 saved_hosts
	emptyTunnels := OverwriteGlobalImport(current, GlobalExportFile{
		App:        ExportAppName,
		Scope:      ExportScopeAll,
		Version:    ExportVersion,
		SavedHosts: []SavedHost{{ID: "only-sh", Alias: "Only", Host: "only.example.com"}},
		Tunnels:    []TunnelConfig{},
	})
	if len(emptyTunnels.Tunnels) != 1 || emptyTunnels.ActiveID != emptyTunnels.Tunnels[0].ID || len(emptyTunnels.SavedHosts) != 1 {
		t.Fatalf("expected fallback default tunnel + preserved saved_hosts, got tunnels=%d active=%q hosts=%d", len(emptyTunnels.Tunnels), emptyTunnels.ActiveID, len(emptyTunnels.SavedHosts))
	}
}
