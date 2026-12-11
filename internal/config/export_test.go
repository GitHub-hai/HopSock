package config

import (
	"encoding/json"
	"strings"
	"testing"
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
}
