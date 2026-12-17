package config

import (
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWithMigrationCreatesDefaultWhenMissing(t *testing.T) {
	dir := t.TempDir()
	targetPath := filepath.Join(dir, ".hopsock", "hopsock.json")
	legacyPath := filepath.Join(dir, "legacy", "hopsock.json")

	cfg, meta, err := LoadWithMigration(targetPath, legacyPath)
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if meta.MigratedLegacy {
		t.Fatalf("expected MigratedLegacy=false on fresh init")
	}
	if len(cfg.Tunnels) != 1 || cfg.ActiveID != cfg.Tunnels[0].ID {
		t.Fatalf("unexpected default config: %+v", cfg)
	}
	if cfg.Tunnels[0].ListenAddr != "127.0.0.1" || cfg.Tunnels[0].ListenPort != 10808 || cfg.Tunnels[0].Protocol != ProtoSOCKS5 {
		t.Fatalf("unexpected default tunnel: %+v", cfg.Tunnels[0])
	}
	if _, err := os.Stat(targetPath); err != nil {
		t.Fatalf("expected hopsock.json created at %s: %v", targetPath, err)
	}
}

func TestLoadWithMigrationMigratesLegacyConfigAndEncrypts(t *testing.T) {
	dir := t.TempDir()
	targetPath := filepath.Join(dir, "home", ".hopsock", "hopsock.json")
	legacyPath := filepath.Join(dir, "bin", "hopsock.json")

	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatalf("mkdir legacy: %v", err)
	}
	legacyJSON := `{
  "listenAddr": "0.0.0.0",
  "listenPort": 10888,
  "protocol": "socks5",
  "hops": [
    {
      "id": "hop-1",
      "host": "192.168.10.10",
      "port": 2222,
      "username": "deploy",
      "authType": "key",
      "password": "legacy-password",
      "keyPath": "~/.ssh/id_ed25519",
      "passphrase": "secret"
    }
  ]
}`
	if err := os.WriteFile(legacyPath, []byte(legacyJSON), 0o600); err != nil {
		t.Fatalf("write legacy file: %v", err)
	}

	cfg, meta, err := LoadWithMigration(targetPath, legacyPath)
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if !meta.MigratedLegacy || !meta.EncryptedUpgraded {
		t.Fatalf("expected MigratedLegacy=true & EncryptedUpgraded=true, got %+v", meta)
	}
	tun := cfg.Tunnels[0]
	if tun.Hops[0].Password != "legacy-password" || tun.Hops[0].Passphrase != "secret" {
		t.Fatalf("expected decrypted plaintext in memory, got %+v", tun.Hops[0])
	}

	// 验证磁盘文件已加密为 enc:v1:
	rawBytes, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read migrated file: %v", err)
	}
	var diskCfg AppConfig
	if err := json.Unmarshal(rawBytes, &diskCfg); err != nil {
		t.Fatalf("unmarshal disk file: %v", err)
	}
	if !strings.HasPrefix(diskCfg.Tunnels[0].Hops[0].Password, encPrefix) ||
		!strings.HasPrefix(diskCfg.Tunnels[0].Hops[0].Passphrase, encPrefix) {
		t.Fatalf("expected enc:v1: on disk, got pw=%q pp=%q",
			diskCfg.Tunnels[0].Hops[0].Password, diskCfg.Tunnels[0].Hops[0].Passphrase)
	}

	// 再次加载应直接读取密文并解密，不再重复触发升级
	cfg2, meta2, err := LoadWithMigration(targetPath, legacyPath)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if meta2.MigratedLegacy || meta2.EncryptedUpgraded || cfg2.Tunnels[0].Hops[0].Passphrase != "secret" {
		t.Fatalf("unexpected reload result: meta=%+v hop=%+v", meta2, cfg2.Tunnels[0].Hops[0])
	}
}

func TestSaveToFileDoesNotMutateInMemoryPlaintextAndAutoUpgradesPlaintextFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	in := AppConfig{
		ActiveID: "t1",
		Tunnels: []TunnelConfig{
			{
				ID:         "t1",
				Name:       "生产",
				ListenAddr: "127.0.0.1",
				ListenPort: 10808,
				Protocol:   ProtoMixed,
				Hops: []HopConfig{
					{ID: "h1", Host: "10.0.0.1", Port: 22, Username: "root", AuthType: AuthPassword, Password: "plain-password", Passphrase: "plain-passphrase"},
				},
			},
		},
	}

	if err := SaveToFile(path, in); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	// 确保内存中传入的配置对象未被加密污染
	if in.Tunnels[0].Hops[0].Password != "plain-password" || in.Tunnels[0].Hops[0].Passphrase != "plain-passphrase" {
		t.Fatalf("SaveToFile mutated in-memory plaintext: %+v", in.Tunnels[0].Hops[0])
	}

	// 模拟老版明文多隧道 JSON 文件原地升级
	plainJSON := `{
  "active_id": "t1",
  "tunnels": [
    {
      "id": "t1",
      "name": "老明文",
      "listenAddr": "127.0.0.1",
      "listenPort": 10808,
      "protocol": "mixed",
      "hops": [
        {
          "id": "h1",
          "host": "10.0.0.1",
          "port": 22,
          "username": "root",
          "authType": "password",
          "password": "old-plain-password",
          "keyPath": "",
          "passphrase": "old-plain-passphrase"
        }
      ]
    }
  ]
}`
	if err := os.WriteFile(path, []byte(plainJSON), 0o600); err != nil {
		t.Fatalf("write plain json: %v", err)
	}

	loaded, meta, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if !meta.EncryptedUpgraded {
		t.Fatalf("expected EncryptedUpgraded=true for plaintext file")
	}
	if loaded.Tunnels[0].Hops[0].Password != "old-plain-password" || loaded.Tunnels[0].Hops[0].Passphrase != "old-plain-passphrase" {
		t.Fatalf("loaded plaintext mismatch: %+v", loaded.Tunnels[0].Hops[0])
	}

	rawAfter, _ := os.ReadFile(path)
	if strings.Contains(string(rawAfter), "old-plain-password") || !strings.Contains(string(rawAfter), encPrefix) {
		t.Fatalf("expected plaintext upgraded to enc:v1: on disk")
	}
}

func TestLoadHandlesWrongMachineKeyGracefully(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	keyA := sha256.Sum256([]byte("device-1"))
	keyB := sha256.Sum256([]byte("device-2"))

	keyProvider = func() ([]byte, error) { return keyA[:], nil }
	in := AppConfig{
		ActiveID: "t1",
		Tunnels: []TunnelConfig{
			{
				ID:         "t1",
				Name:       "跨机测试",
				ListenAddr: "127.0.0.1",
				ListenPort: 10808,
				Protocol:   ProtoMixed,
				Hops: []HopConfig{
					{ID: "h1", Host: "10.0.0.1", Port: 22, Username: "root", AuthType: AuthPassword, Password: "secret"},
				},
			},
		},
	}
	if err := SaveToFile(path, in); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	keyProvider = func() ([]byte, error) { return keyB[:], nil }
	loaded, meta, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("expected no fatal error on decrypt failure, got: %v", err)
	}
	if loaded.Tunnels[0].Hops[0].Password != "" {
		t.Fatalf("expected failed password cleared to empty, got %q", loaded.Tunnels[0].Hops[0].Password)
	}
	if len(meta.Warnings) != 1 || meta.Warnings[0].TunnelID != "t1" {
		t.Fatalf("expected 1 warning for tunnel t1, got %+v", meta.Warnings)
	}
}

func TestTunnelValidateForConnect(t *testing.T) {
	tun := DefaultTunnel(1, 10808)
	if err := tun.ValidateForConnect(); err == nil || !strings.Contains(err.Error(), "#1") {
		t.Fatalf("expected #1 host validation error, got: %v", err)
	}
	tun.Hops[0].Host = "example.com"
	tun.Hops[0].AuthType = AuthKey
	tun.Hops[0].KeyPath = ""
	if err := tun.ValidateForConnect(); err == nil || !strings.Contains(strings.ToLower(err.Error()), "private key") {
		t.Fatalf("expected key path validation error, got: %v", err)
	}
}

func TestLanguagePersistenceAndDefault(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()
	keyProvider = func() ([]byte, error) {
		sum := sha256.Sum256([]byte("lang-test-device"))
		return sum[:], nil
	}

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	in := DefaultConfig()
	in.Language = "en"
	if err := SaveToFile(path, in); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	loaded, _, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if loaded.Language != LangEN {
		t.Fatalf("expected Language=%q, got %q", LangEN, loaded.Language)
	}

	// 非法或空语言应自动回退为 zh
	in.Language = "fr"
	in.Normalize()
	if in.Language != LangZH {
		t.Fatalf("expected fallback Language=%q, got %q", LangZH, in.Language)
	}
}

func TestThemePersistenceAndDefault(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()
	keyProvider = func() ([]byte, error) {
		sum := sha256.Sum256([]byte("theme-test-device"))
		return sum[:], nil
	}

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	def := DefaultConfig()
	if def.Theme != "" {
		t.Fatalf("expected default Theme empty, got %q", def.Theme)
	}

	def.Theme = ThemeLight
	if err := SaveToFile(path, def); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	loaded, _, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if loaded.Theme != ThemeLight {
		t.Fatalf("expected Theme=%q, got %q", ThemeLight, loaded.Theme)
	}

	loaded.Theme = "system"
	loaded.Normalize()
	if loaded.Theme != "" {
		t.Fatalf("expected system/unknown theme normalized to empty, got %q", loaded.Theme)
	}
}

func TestSavedHostsEncryptionSyncAndDelete(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()
	keyProvider = func() ([]byte, error) {
		sum := sha256.Sum256([]byte("saved-hosts-test-device"))
		return sum[:], nil
	}

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	cfg := AppConfig{
		ActiveID: "t1",
		Tunnels: []TunnelConfig{
			{
				ID:         "t1",
				Name:       "隧道1",
				ListenAddr: "127.0.0.1",
				ListenPort: 10808,
				Protocol:   ProtoMixed,
				Hops: []HopConfig{
					{ID: "h1", SavedHostID: "sh-1", Host: "10.0.0.1", Port: 22, Username: "root", AuthType: AuthPassword, Password: "old"},
				},
			},
			{
				ID:         "t2",
				Name:       "隧道2",
				ListenAddr: "127.0.0.1",
				ListenPort: 10809,
				Protocol:   ProtoSOCKS5,
				Hops: []HopConfig{
					{ID: "h2", SavedHostID: "sh-1", Host: "10.0.0.1", Port: 22, Username: "root", AuthType: AuthPassword, Password: "old"},
					{ID: "h3", SavedHostID: "", Host: "10.0.0.99", Port: 22, Username: "other", AuthType: AuthPassword, Password: "keep"},
				},
			},
		},
		SavedHosts: []SavedHost{
			{ID: "sh-1", Alias: "跳板A", Host: "10.0.0.1", Port: 22, User: "root", AuthType: AuthPassword, Password: "old", Passphrase: "pp"},
		},
	}

	// 联动同步更新
	synced := cfg.SyncSavedHost(SavedHost{
		ID:         "sh-1",
		Alias:      "跳板A-新版",
		Host:       "10.0.0.2",
		Port:       2222,
		User:       "ops",
		AuthType:   AuthKey,
		Password:   "new-pw",
		KeyPath:    "~/.ssh/id_ed25519",
		Passphrase: "new-pp",
	})
	if synced != 2 {
		t.Fatalf("expected 2 synced hops across tunnels, got %d", synced)
	}
	if cfg.Tunnels[0].Hops[0].Host != "10.0.0.2" || cfg.Tunnels[1].Hops[0].Port != 2222 || cfg.Tunnels[1].Hops[0].Passphrase != "new-pp" {
		t.Fatalf("synced hops mismatch: %+v %+v", cfg.Tunnels[0].Hops[0], cfg.Tunnels[1].Hops[0])
	}
	if cfg.Tunnels[1].Hops[1].Password != "keep" {
		t.Fatalf("unlinked hop was unexpectedly modified")
	}

	// 落盘加密且不污染内存
	if err := SaveToFile(path, cfg); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}
	if cfg.SavedHosts[0].Password != "new-pw" || cfg.SavedHosts[0].Passphrase != "new-pp" {
		t.Fatalf("SaveToFile mutated in-memory SavedHost secrets")
	}

	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "new-pw") || strings.Contains(string(raw), "new-pp") {
		t.Fatalf("disk file contains plaintext secrets in saved_hosts")
	}

	loaded, _, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if loaded.SavedHosts[0].Password != "new-pw" || loaded.SavedHosts[0].Passphrase != "new-pp" {
		t.Fatalf("decrypted SavedHost secrets mismatch: %+v", loaded.SavedHosts[0])
	}

	// 删除节点后应解除关联但保留跳板现有字段
	cleared := loaded.DeleteSavedHost("sh-1")
	if cleared != 2 || len(loaded.SavedHosts) != 0 {
		t.Fatalf("expected 2 cleared hops and 0 saved hosts, got cleared=%d len=%d", cleared, len(loaded.SavedHosts))
	}
	if loaded.Tunnels[0].Hops[0].SavedHostID != "" || loaded.Tunnels[0].Hops[0].Host != "10.0.0.2" {
		t.Fatalf("expected SavedHostID cleared while keeping host fields: %+v", loaded.Tunnels[0].Hops[0])
	}
}

func TestCloseActionPersistenceAndBackwardCompat(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()
	keyProvider = func() ([]byte, error) {
		sum := sha256.Sum256([]byte("close-action-test-device"))
		return sum[:], nil
	}

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	// 老配置缺省 close_action 时应向后兼容解析为 ""，且隧道与节点无损继承
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	legacyNoCloseAction := `{
  "language": "zh",
  "theme": "dark",
  "active_id": "t1",
  "saved_hosts": [
    {
      "id": "sh-1",
      "alias": "生产跳板",
      "host": "10.0.0.10",
      "port": 22,
      "user": "root",
      "auth_type": "password",
      "password": "legacy-node-password"
    }
  ],
  "tunnels": [
    {
      "id": "t1",
      "name": "老隧道",
      "listenAddr": "127.0.0.1",
      "listenPort": 10808,
      "protocol": "mixed",
      "hops": [
        {
          "id": "h1",
          "saved_host_id": "sh-1",
          "host": "10.0.0.10",
          "port": 22,
          "username": "root",
          "authType": "password",
          "password": "legacy-node-password"
        }
      ]
    }
  ]
}`
	if err := os.WriteFile(path, []byte(legacyNoCloseAction), 0o600); err != nil {
		t.Fatalf("write legacy json: %v", err)
	}

	loaded, meta, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if !meta.EncryptedUpgraded {
		t.Fatalf("expected EncryptedUpgraded=true for plaintext legacy file")
	}
	if loaded.CloseAction != CloseActionAsk {
		t.Fatalf("expected missing close_action to default to %q, got %q", CloseActionAsk, loaded.CloseAction)
	}
	if loaded.Tunnels[0].Hops[0].Password != "legacy-node-password" || loaded.SavedHosts[0].Password != "legacy-node-password" {
		t.Fatalf("expected existing tunnel and saved_hosts secrets preserved")
	}

	// 验证 "tray" 和 "quit" 持久化，以及非法值规范化为 ""
	loaded.CloseAction = CloseActionTray
	if err := SaveToFile(path, loaded); err != nil {
		t.Fatalf("SaveToFile tray failed: %v", err)
	}
	reloaded, _, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("reload tray failed: %v", err)
	}
	if reloaded.CloseAction != CloseActionTray {
		t.Fatalf("expected CloseAction=%q, got %q", CloseActionTray, reloaded.CloseAction)
	}

	reloaded.CloseAction = "QUIT"
	reloaded.Normalize()
	if reloaded.CloseAction != CloseActionQuit {
		t.Fatalf("expected normalized CloseAction=%q, got %q", CloseActionQuit, reloaded.CloseAction)
	}

	reloaded.CloseAction = "invalid-choice"
	reloaded.Normalize()
	if reloaded.CloseAction != CloseActionAsk {
		t.Fatalf("expected invalid CloseAction normalized to %q, got %q", CloseActionAsk, reloaded.CloseAction)
	}
}

func TestWindowStatePersistenceAndBackwardCompat(t *testing.T) {
	origProvider := keyProvider
	defer func() { keyProvider = origProvider }()
	keyProvider = func() ([]byte, error) {
		sum := sha256.Sum256([]byte("window-state-test-device"))
		return sum[:], nil
	}

	dir := t.TempDir()
	path := filepath.Join(dir, ".hopsock", "hopsock.json")

	// 文件不存在时 PeekWindowStateFromFile 应返回 380x650, false
	w, h, maxFlag := PeekWindowStateFromFile(path)
	if w != DefaultWindowWidth || h != DefaultWindowHeight || maxFlag {
		t.Fatalf("expected default peek (380, 650, false), got (%d, %d, %v)", w, h, maxFlag)
	}

	// 老配置缺省 window_* 字段时应向后兼容回退为 380x650 且 WindowMaximized=false
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	legacyJSON := `{"active_id":"t1","tunnels":[{"id":"t1","name":"老配置","listenAddr":"127.0.0.1","listenPort":10808,"protocol":"mixed","hops":[{"id":"h1","host":"10.0.0.1","port":22,"username":"root","authType":"password","password":"pw"}]}]}`
	if err := os.WriteFile(path, []byte(legacyJSON), 0o600); err != nil {
		t.Fatalf("write legacy json: %v", err)
	}

	loaded, _, err := LoadWithMigration(path, "")
	if err != nil {
		t.Fatalf("LoadWithMigration failed: %v", err)
	}
	if loaded.WindowWidth != DefaultWindowWidth || loaded.WindowHeight != DefaultWindowHeight || loaded.WindowMaximized {
		t.Fatalf("expected legacy window fallback (380, 650, false), got (%d, %d, %v)", loaded.WindowWidth, loaded.WindowHeight, loaded.WindowMaximized)
	}

	// 保存自定义尺寸与最大化标记并只读读取验证
	loaded.WindowWidth = 640
	loaded.WindowHeight = 920
	loaded.WindowMaximized = true
	if err := SaveToFile(path, loaded); err != nil {
		t.Fatalf("SaveToFile failed: %v", err)
	}

	pw, ph, pmax := PeekWindowStateFromFile(path)
	if pw != 640 || ph != 920 || !pmax {
		t.Fatalf("expected peek (640, 920, true), got (%d, %d, %v)", pw, ph, pmax)
	}

	// 过小尺寸应钳位至 MinWindowWidth x MinWindowHeight (380x650)
	loaded.WindowWidth = 200
	loaded.WindowHeight = 300
	loaded.Normalize()
	if loaded.WindowWidth != MinWindowWidth || loaded.WindowHeight != MinWindowHeight {
		t.Fatalf("expected clamped size (%d, %d), got (%d, %d)", MinWindowWidth, MinWindowHeight, loaded.WindowWidth, loaded.WindowHeight)
	}

	// 超宽尺寸应钳位至 MaxWindowWidth (900)
	loaded.WindowWidth = 1400
	loaded.WindowHeight = 720
	loaded.Normalize()
	if loaded.WindowWidth != MaxWindowWidth || loaded.WindowHeight != 720 {
		t.Fatalf("expected clamped max width (%d, 720), got (%d, %d)", MaxWindowWidth, loaded.WindowWidth, loaded.WindowHeight)
	}
}
