package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// AuthType 表示 SSH 跳板节点的认证方式。
type AuthType string

const (
	AuthPassword AuthType = "password"
	AuthKey      AuthType = "key"
)

// ProtocolType 表示本地代理监听协议类型。
type ProtocolType string

const (
	ProtoMixed  ProtocolType = "mixed"
	ProtoSOCKS5 ProtocolType = "socks5"
	ProtoHTTP   ProtocolType = "http"
	ProtoSOCKS4 ProtocolType = "socks4"
)

// 支持的界面语言标识。
const (
	LangZH = "zh"
	LangEN = "en"
)

// 支持的主题模式（空字符串表示跟随系统）。
const (
	ThemeLight = "light"
	ThemeDark  = "dark"
)

// 支持的窗口关闭行为（空字符串表示每次询问）。
const (
	CloseActionAsk  = ""
	CloseActionTray = "tray"
	CloseActionQuit = "quit"
)

// 默认窗口尺寸与最小/最大尺寸限制。
const (
	DefaultWindowWidth  = 380
	DefaultWindowHeight = 650
	MinWindowWidth      = 380
	MinWindowHeight     = 650
	MaxWindowWidth      = 900
)

// HopConfig 描述单个 SSH 跳板节点配置。
type HopConfig struct {
	ID          string   `json:"id"`
	SavedHostID string   `json:"saved_host_id,omitempty"`
	Host        string   `json:"host"`
	Port        int      `json:"port"`
	Username    string   `json:"username"`
	AuthType    AuthType `json:"authType"`
	Password    string   `json:"password"`
	KeyPath     string   `json:"keyPath"`
	Passphrase  string   `json:"passphrase"`
}

// SavedHost 描述常用 SSH 节点库中的一条收藏节点。
type SavedHost struct {
	ID         string   `json:"id"`
	Alias      string   `json:"alias"`
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	User       string   `json:"user"`
	AuthType   AuthType `json:"auth_type"`
	Password   string   `json:"password"`
	KeyPath    string   `json:"key_path"`
	Passphrase string   `json:"passphrase"`
}

// TunnelConfig 描述单条独立的代理隧道配置（适配多隧道并发与按端口分流）。
type TunnelConfig struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	ListenAddr string       `json:"listenAddr"`
	ListenPort int          `json:"listenPort"`
	Protocol   ProtocolType `json:"protocol"`
	ProxyUser  string       `json:"proxy_user,omitempty"`
	ProxyPass  string       `json:"proxy_pass,omitempty"`
	Hops       []HopConfig  `json:"hops"`
}

// AppConfig 描述 HopSock 全局多隧道配置。
type AppConfig struct {
	Language        string         `json:"language,omitempty"`
	Theme           string         `json:"theme"`
	CloseAction     string         `json:"close_action"`
	WindowWidth     int            `json:"window_width"`
	WindowHeight    int            `json:"window_height"`
	WindowMaximized bool           `json:"window_maximized"`
	ActiveID        string         `json:"active_id"`
	Tunnels         []TunnelConfig `json:"tunnels"`
	SavedHosts      []SavedHost    `json:"saved_hosts"`
}

// LoadWarning 记录配置加载过程中遇到的非致命告警（如跨设备凭据解密失败）。
type LoadWarning struct {
	TunnelID string
	Message  string
}

// LoadMeta 汇总配置文件加载与自动迁移、自动加密升级状态。
type LoadMeta struct {
	Path              string
	MigratedLegacy    bool
	EncryptedUpgraded bool
	Warnings          []LoadWarning
}

// legacyAppConfig 用于兼容并自动迁移旧版单隧道 hopsock.json。
type legacyAppConfig struct {
	ListenAddr string       `json:"listenAddr"`
	ListenPort int          `json:"listenPort"`
	Protocol   ProtocolType `json:"protocol"`
	Hops       []HopConfig  `json:"hops"`
}

var saveMu sync.Mutex

// Clone 返回 AppConfig 的完整深拷贝，确保加密序列化过程不污染内存明文副本。
func (c AppConfig) Clone() AppConfig {
	out := AppConfig{
		Language:        c.Language,
		Theme:           c.Theme,
		CloseAction:     c.CloseAction,
		WindowWidth:     c.WindowWidth,
		WindowHeight:    c.WindowHeight,
		WindowMaximized: c.WindowMaximized,
		ActiveID:        c.ActiveID,
		Tunnels:         make([]TunnelConfig, len(c.Tunnels)),
		SavedHosts:      make([]SavedHost, len(c.SavedHosts)),
	}
	copy(out.SavedHosts, c.SavedHosts)
	for i, t := range c.Tunnels {
		tCopy := t
		tCopy.Hops = make([]HopConfig, len(t.Hops))
		copy(tCopy.Hops, t.Hops)
		out.Tunnels[i] = tCopy
	}
	return out
}

// ConfigDir 返回用户家目录下的 ~/.hopsock 配置目录。
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to resolve home directory: %w", err)
	}
	return filepath.Join(home, ".hopsock"), nil
}

// ConfigPath 返回 ~/.hopsock/hopsock.json 绝对路径。
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hopsock.json"), nil
}

// LegacyConfigPath 返回旧版二进制同级目录下的 hopsock.json 路径（仅用于首次迁移）。
func LegacyConfigPath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to resolve executable path: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	return filepath.Join(filepath.Dir(exePath), "hopsock.json"), nil
}

// DefaultTunnel 返回一条默认隧道配置。
func DefaultTunnel(index, port int) TunnelConfig {
	if index < 1 {
		index = 1
	}
	if port < 1 || port > 65535 {
		port = 10808
	}
	name := fmt.Sprintf("隧道 %d", index)
	if index == 1 {
		name = "默认隧道"
	}
	return TunnelConfig{
		ID:         fmt.Sprintf("tunnel-%d", index),
		Name:       name,
		ListenAddr: "127.0.0.1",
		ListenPort: port,
		Protocol:   ProtoSOCKS5,
		Hops: []HopConfig{
			{
				ID:       fmt.Sprintf("hop-%d-1", index),
				Host:     "",
				Port:     22,
				Username: "root",
				AuthType: AuthPassword,
			},
		},
	}
}

// DefaultConfig 返回首次运行时的默认多隧道配置（包含 1 条默认隧道）。
func DefaultConfig() AppConfig {
	t := DefaultTunnel(1, 10808)
	return AppConfig{
		Language:        LangZH,
		WindowWidth:     DefaultWindowWidth,
		WindowHeight:    DefaultWindowHeight,
		WindowMaximized: false,
		ActiveID:        t.ID,
		Tunnels:         []TunnelConfig{t},
		SavedHosts:      []SavedHost{},
	}
}

// Normalize 对单条隧道配置进行默认值兜底与字段规范化。
func (t *TunnelConfig) Normalize(fallbackIdx int) {
	if fallbackIdx < 1 {
		fallbackIdx = 1
	}
	t.ID = strings.TrimSpace(t.ID)
	if t.ID == "" {
		t.ID = fmt.Sprintf("tunnel-%d", fallbackIdx)
	}
	t.Name = strings.TrimSpace(t.Name)

	addr := strings.TrimSpace(t.ListenAddr)
	if addr != "0.0.0.0" {
		addr = "127.0.0.1"
	}
	t.ListenAddr = addr

	if t.ListenPort <= 0 || t.ListenPort > 65535 {
		t.ListenPort = 10808
	}

	switch t.Protocol {
	case ProtoMixed, ProtoSOCKS5, ProtoHTTP, ProtoSOCKS4:
	default:
		t.Protocol = ProtoSOCKS5
	}
	t.ProxyUser = strings.TrimSpace(t.ProxyUser)

	if len(t.Hops) == 0 {
		t.Hops = []HopConfig{
			{
				ID:       fmt.Sprintf("hop-%s-1", t.ID),
				Host:     "",
				Port:     22,
				Username: "root",
				AuthType: AuthPassword,
			},
		}
		return
	}

	for i := range t.Hops {
		h := &t.Hops[i]
		h.ID = strings.TrimSpace(h.ID)
		if h.ID == "" {
			h.ID = fmt.Sprintf("hop-%s-%d", t.ID, i+1)
		}
		h.SavedHostID = strings.TrimSpace(h.SavedHostID)
		h.Host = strings.TrimSpace(h.Host)
		if h.Port <= 0 || h.Port > 65535 {
			h.Port = 22
		}
		h.Username = strings.TrimSpace(h.Username)
		if h.Username == "" {
			h.Username = "root"
		}
		if h.AuthType != AuthKey {
			h.AuthType = AuthPassword
		}
		h.KeyPath = strings.TrimSpace(h.KeyPath)
	}
}

// NormalizeLanguage 规范化界面语言代码，仅保留 "en"，其余均回退为 "zh"。
func NormalizeLanguage(lang string) string {
	if strings.EqualFold(strings.TrimSpace(lang), LangEN) {
		return LangEN
	}
	return LangZH
}

// NormalizeTheme 规范化主题模式，仅保留 "light" 或 "dark"，其余（含 "system" 与空值）一律返回 "" 表示跟随系统。
func NormalizeTheme(theme string) string {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case ThemeLight:
		return ThemeLight
	case ThemeDark:
		return ThemeDark
	default:
		return ""
	}
}

// NormalizeCloseAction 规范化窗口关闭行为，仅保留 "tray" 或 "quit"，其余一律返回 "" 表示每次询问。
func NormalizeCloseAction(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case CloseActionTray:
		return CloseActionTray
	case CloseActionQuit:
		return CloseActionQuit
	default:
		return CloseActionAsk
	}
}

// NormalizeWindowSize 规范化普通窗口尺寸：缺省回退默认 380×650，过小时钳位至 380×650，宽度上限 900。
func NormalizeWindowSize(width, height int) (int, int) {
	if width <= 0 {
		width = DefaultWindowWidth
	} else if width < MinWindowWidth {
		width = MinWindowWidth
	} else if width > MaxWindowWidth {
		width = MaxWindowWidth
	}
	if height <= 0 {
		height = DefaultWindowHeight
	} else if height < MinWindowHeight {
		height = MinWindowHeight
	}
	return width, height
}

// PeekWindowState 只读读取 ~/.hopsock/hopsock.json 中的窗口尺寸与最大化标记（不解密、不迁移、不写入），供启动 Wails 前初始化窗口尺寸。
func PeekWindowState() (width, height int, maximized bool) {
	path, err := ConfigPath()
	if err != nil {
		return DefaultWindowWidth, DefaultWindowHeight, false
	}
	return PeekWindowStateFromFile(path)
}

// PeekWindowStateFromFile 从指定配置文件只读解析窗口尺寸与最大化状态，缺失或异常时安全回退默认值。
func PeekWindowStateFromFile(path string) (width, height int, maximized bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return DefaultWindowWidth, DefaultWindowHeight, false
	}
	var partial struct {
		WindowWidth     int  `json:"window_width"`
		WindowHeight    int  `json:"window_height"`
		WindowMaximized bool `json:"window_maximized"`
	}
	if err := json.Unmarshal(raw, &partial); err != nil {
		return DefaultWindowWidth, DefaultWindowHeight, false
	}
	w, h := NormalizeWindowSize(partial.WindowWidth, partial.WindowHeight)
	return w, h, partial.WindowMaximized
}

// Normalize 对全局多隧道配置及常用节点库进行规范化、ID 去重及 ActiveID 兜底。
func (c *AppConfig) Normalize() {
	lang := NormalizeLanguage(c.Language)
	theme := NormalizeTheme(c.Theme)
	closeAction := NormalizeCloseAction(c.CloseAction)
	winW, winH := NormalizeWindowSize(c.WindowWidth, c.WindowHeight)
	winMax := c.WindowMaximized
	if len(c.Tunnels) == 0 {
		saved := c.SavedHosts
		*c = DefaultConfig()
		c.Language = lang
		c.Theme = theme
		c.CloseAction = closeAction
		c.WindowWidth = winW
		c.WindowHeight = winH
		c.WindowMaximized = winMax
		c.SavedHosts = saved
	} else {
		c.Language = lang
		c.Theme = theme
		c.CloseAction = closeAction
		c.WindowWidth = winW
		c.WindowHeight = winH
		c.WindowMaximized = winMax
	}

	if c.SavedHosts == nil {
		c.SavedHosts = []SavedHost{}
	} else {
		seenHosts := make(map[string]struct{}, len(c.SavedHosts))
		for i := range c.SavedHosts {
			sh := &c.SavedHosts[i]
			sh.ID = strings.TrimSpace(sh.ID)
			if sh.ID == "" {
				sh.ID = fmt.Sprintf("host-%d", i+1)
			}
			if _, dup := seenHosts[sh.ID]; dup {
				suffix := i + 1
				for {
					cand := fmt.Sprintf("%s-%d", sh.ID, suffix)
					if _, exists := seenHosts[cand]; !exists {
						sh.ID = cand
						break
					}
					suffix++
				}
			}
			seenHosts[sh.ID] = struct{}{}
			sh.Alias = strings.TrimSpace(sh.Alias)
			sh.Host = strings.TrimSpace(sh.Host)
			if sh.Port <= 0 || sh.Port > 65535 {
				sh.Port = 22
			}
			sh.User = strings.TrimSpace(sh.User)
			if sh.User == "" {
				sh.User = "root"
			}
			if sh.AuthType != AuthKey {
				sh.AuthType = AuthPassword
			}
			sh.KeyPath = strings.TrimSpace(sh.KeyPath)
			if sh.Alias == "" && sh.Host != "" {
				sh.Alias = fmt.Sprintf("%s@%s:%d", sh.User, sh.Host, sh.Port)
			}
		}
	}

	seenIDs := make(map[string]struct{}, len(c.Tunnels))
	for i := range c.Tunnels {
		c.Tunnels[i].Normalize(i + 1)
		id := c.Tunnels[i].ID
		if _, dup := seenIDs[id]; dup {
			suffix := i + 1
			for {
				candidate := fmt.Sprintf("%s-%d", id, suffix)
				if _, exists := seenIDs[candidate]; !exists {
					c.Tunnels[i].ID = candidate
					id = candidate
					break
				}
				suffix++
			}
		}
		seenIDs[id] = struct{}{}
	}

	c.ActiveID = strings.TrimSpace(c.ActiveID)
	if _, ok := seenIDs[c.ActiveID]; !ok {
		c.ActiveID = c.Tunnels[0].ID
	}
}

// FindTunnel 按 ID 查找隧道配置。
func (c AppConfig) FindTunnel(id string) (TunnelConfig, bool) {
	for _, t := range c.Tunnels {
		if t.ID == id {
			return t, true
		}
	}
	return TunnelConfig{}, false
}

// SyncSavedHost 新增或更新常用节点，并自动同步所有隧道中关联了该 SavedHostID 的跳板参数。
func (c *AppConfig) SyncSavedHost(host SavedHost) int {
	host.ID = strings.TrimSpace(host.ID)
	host.Alias = strings.TrimSpace(host.Alias)
	host.Host = strings.TrimSpace(host.Host)
	if host.Port <= 0 || host.Port > 65535 {
		host.Port = 22
	}
	host.User = strings.TrimSpace(host.User)
	if host.User == "" {
		host.User = "root"
	}
	if host.AuthType != AuthKey {
		host.AuthType = AuthPassword
	}
	host.KeyPath = strings.TrimSpace(host.KeyPath)
	if host.Alias == "" && host.Host != "" {
		host.Alias = fmt.Sprintf("%s@%s:%d", host.User, host.Host, host.Port)
	}

	replaced := false
	for i := range c.SavedHosts {
		if c.SavedHosts[i].ID == host.ID {
			c.SavedHosts[i] = host
			replaced = true
			break
		}
	}
	if !replaced {
		c.SavedHosts = append(c.SavedHosts, host)
	}

	synced := 0
	for ti := range c.Tunnels {
		for hi := range c.Tunnels[ti].Hops {
			hop := &c.Tunnels[ti].Hops[hi]
			if hop.SavedHostID == host.ID {
				hop.Host = host.Host
				hop.Port = host.Port
				hop.Username = host.User
				hop.AuthType = host.AuthType
				hop.Password = host.Password
				hop.KeyPath = host.KeyPath
				hop.Passphrase = host.Passphrase
				synced++
			}
		}
	}
	return synced
}

// DeleteSavedHost 从常用节点库移除指定节点，并清空所有引用它的跳板的 SavedHostID（保留跳板现有字段）。
func (c *AppConfig) DeleteSavedHost(hostID string) int {
	hostID = strings.TrimSpace(hostID)
	if hostID == "" {
		return 0
	}
	next := make([]SavedHost, 0, len(c.SavedHosts))
	for _, sh := range c.SavedHosts {
		if sh.ID != hostID {
			next = append(next, sh)
		}
	}
	c.SavedHosts = next

	cleared := 0
	for ti := range c.Tunnels {
		for hi := range c.Tunnels[ti].Hops {
			if c.Tunnels[ti].Hops[hi].SavedHostID == hostID {
				c.Tunnels[ti].Hops[hi].SavedHostID = ""
				cleared++
			}
		}
	}
	return cleared
}

// ValidateForConnect 在启动隧道前校验所有必填项与端口范围。
func (t TunnelConfig) ValidateForConnect() error {
	if t.ListenPort < 1 || t.ListenPort > 65535 {
		return fmt.Errorf("local listen port must be between 1 and 65535")
	}
	if len(t.Hops) == 0 {
		return fmt.Errorf("at least 1 SSH hop is required")
	}
	for i, h := range t.Hops {
		idx := i + 1
		if strings.TrimSpace(h.Host) == "" {
			return fmt.Errorf("hop #%d host address is required", idx)
		}
		if h.Port < 1 || h.Port > 65535 {
			return fmt.Errorf("hop #%d SSH port must be between 1 and 65535", idx)
		}
		if strings.TrimSpace(h.Username) == "" {
			return fmt.Errorf("hop #%d username is required", idx)
		}
		if h.AuthType == AuthKey && strings.TrimSpace(h.KeyPath) == "" {
			return fmt.Errorf("hop #%d private key path is required", idx)
		}
	}
	return nil
}

// Load 从 ~/.hopsock/hopsock.json 读取配置（自动解密），并支持老版配置迁移与明文原地加密升级。
func Load() (AppConfig, LoadMeta, error) {
	targetPath, err := ConfigPath()
	if err != nil {
		return DefaultConfig(), LoadMeta{}, err
	}
	legacyPath, _ := LegacyConfigPath()
	cfg, meta, err := LoadWithMigration(targetPath, legacyPath)
	meta.Path = targetPath
	return cfg, meta, err
}

// LoadWithMigration 加载目标配置文件；自动解密凭据、迁移旧版单隧道配置并将老明文升级为密文。
func LoadWithMigration(targetPath, legacyPath string) (AppConfig, LoadMeta, error) {
	meta := LoadMeta{Path: targetPath}

	data, err := os.ReadFile(targetPath)
	if err == nil {
		cfg, upgradedLegacy, parseErr := parseAppOrLegacyConfig(data)
		if parseErr != nil {
			return DefaultConfig(), meta, fmt.Errorf("failed to parse config file: %w", parseErr)
		}
		meta.MigratedLegacy = upgradedLegacy

		hasPlaintext, warnings := decryptConfigSecrets(&cfg)
		meta.Warnings = warnings

		if hasPlaintext || upgradedLegacy {
			if saveErr := SaveToFile(targetPath, cfg); saveErr == nil && hasPlaintext {
				meta.EncryptedUpgraded = true
			}
		}
		return cfg, meta, nil
	}

	if !errors.Is(err, os.ErrNotExist) {
		return DefaultConfig(), meta, fmt.Errorf("failed to read config file: %w", err)
	}

	// ~/.hopsock/hopsock.json 不存在时，检查旧版二进制同级目录 hopsock.json
	if legacyPath != "" && !pathsEqual(targetPath, legacyPath) {
		if legacyData, legErr := os.ReadFile(legacyPath); legErr == nil {
			cfg, _, parseErr := parseAppOrLegacyConfig(legacyData)
			if parseErr == nil {
				meta.MigratedLegacy = true
				hasPlaintext, warnings := decryptConfigSecrets(&cfg)
				meta.Warnings = warnings
				if saveErr := SaveToFile(targetPath, cfg); saveErr != nil {
					return cfg, meta, fmt.Errorf("failed to save migrated legacy config: %w", saveErr)
				}
				if hasPlaintext {
					meta.EncryptedUpgraded = true
				}
				return cfg, meta, nil
			}
		}
	}

	def := DefaultConfig()
	if saveErr := SaveToFile(targetPath, def); saveErr != nil {
		return def, meta, fmt.Errorf("failed to initialize default config file: %w", saveErr)
	}
	return def, meta, nil
}

func decryptConfigSecrets(cfg *AppConfig) (hasPlaintext bool, warnings []LoadWarning) {
	for ti := range cfg.Tunnels {
		tun := &cfg.Tunnels[ti]
		tunLabel := tun.Name
		if tunLabel == "" {
			tunLabel = fmt.Sprintf("port %d", tun.ListenPort)
		}
		if tun.ProxyPass != "" {
			plain, wasEnc, err := DecryptSecret(tun.ProxyPass)
			if err != nil {
				tun.ProxyPass = ""
				warnings = append(warnings, LoadWarning{
					TunnelID: tun.ID,
					Message:  fmt.Sprintf("Tunnel [%s] proxy password decryption failed (possibly from another machine); cleared", tunLabel),
				})
			} else {
				tun.ProxyPass = plain
				if !wasEnc {
					hasPlaintext = true
				}
			}
		}
		for hi := range tun.Hops {
			hop := &tun.Hops[hi]
			if hop.Password != "" {
				plain, wasEnc, err := DecryptSecret(hop.Password)
				if err != nil {
					hop.Password = ""
					warnings = append(warnings, LoadWarning{
						TunnelID: tun.ID,
						Message:  fmt.Sprintf("Tunnel [%s] hop #%d password decryption failed (possibly from another machine); cleared", tunLabel, hi+1),
					})
				} else {
					hop.Password = plain
					if !wasEnc {
						hasPlaintext = true
					}
				}
			}
			if hop.Passphrase != "" {
				plain, wasEnc, err := DecryptSecret(hop.Passphrase)
				if err != nil {
					hop.Passphrase = ""
					warnings = append(warnings, LoadWarning{
						TunnelID: tun.ID,
						Message:  fmt.Sprintf("Tunnel [%s] hop #%d key passphrase decryption failed (possibly from another machine); cleared", tunLabel, hi+1),
					})
				} else {
					hop.Passphrase = plain
					if !wasEnc {
						hasPlaintext = true
					}
				}
			}
		}
	}
	for hi := range cfg.SavedHosts {
		sh := &cfg.SavedHosts[hi]
		label := sh.Alias
		if label == "" {
			label = sh.Host
		}
		if sh.Password != "" {
			plain, wasEnc, err := DecryptSecret(sh.Password)
			if err != nil {
				sh.Password = ""
				warnings = append(warnings, LoadWarning{
					Message: fmt.Sprintf("Saved host [%s] password decryption failed (possibly from another machine); cleared", label),
				})
			} else {
				sh.Password = plain
				if !wasEnc {
					hasPlaintext = true
				}
			}
		}
		if sh.Passphrase != "" {
			plain, wasEnc, err := DecryptSecret(sh.Passphrase)
			if err != nil {
				sh.Passphrase = ""
				warnings = append(warnings, LoadWarning{
					Message: fmt.Sprintf("Saved host [%s] key passphrase decryption failed (possibly from another machine); cleared", label),
				})
			} else {
				sh.Passphrase = plain
				if !wasEnc {
					hasPlaintext = true
				}
			}
		}
	}
	return hasPlaintext, warnings
}

func encryptConfigSecrets(cfg *AppConfig) error {
	for ti := range cfg.Tunnels {
		if cfg.Tunnels[ti].ProxyPass != "" {
			enc, err := EncryptSecret(cfg.Tunnels[ti].ProxyPass)
			if err != nil {
				return err
			}
			cfg.Tunnels[ti].ProxyPass = enc
		}
		for hi := range cfg.Tunnels[ti].Hops {
			hop := &cfg.Tunnels[ti].Hops[hi]
			if hop.Password != "" {
				enc, err := EncryptSecret(hop.Password)
				if err != nil {
					return err
				}
				hop.Password = enc
			}
			if hop.Passphrase != "" {
				enc, err := EncryptSecret(hop.Passphrase)
				if err != nil {
					return err
				}
				hop.Passphrase = enc
			}
		}
	}
	for hi := range cfg.SavedHosts {
		sh := &cfg.SavedHosts[hi]
		if sh.Password != "" {
			enc, err := EncryptSecret(sh.Password)
			if err != nil {
				return err
			}
			sh.Password = enc
		}
		if sh.Passphrase != "" {
			enc, err := EncryptSecret(sh.Passphrase)
			if err != nil {
				return err
			}
			sh.Passphrase = enc
		}
	}
	return nil
}

func parseAppOrLegacyConfig(data []byte) (AppConfig, bool, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return AppConfig{}, false, err
	}

	if _, hasTunnels := raw["tunnels"]; hasTunnels {
		var cfg AppConfig
		if err := json.Unmarshal(data, &cfg); err != nil {
			return AppConfig{}, false, err
		}
		cfg.Normalize()
		return cfg, false, nil
	}

	var leg legacyAppConfig
	if err := json.Unmarshal(data, &leg); err != nil {
		return AppConfig{}, false, err
	}
	t := TunnelConfig{
		ID:         "tunnel-1",
		Name:       "默认隧道",
		ListenAddr: leg.ListenAddr,
		ListenPort: leg.ListenPort,
		Protocol:   leg.Protocol,
		Hops:       leg.Hops,
	}
	cfg := AppConfig{
		ActiveID: t.ID,
		Tunnels:  []TunnelConfig{t},
	}
	cfg.Normalize()
	return cfg, true, nil
}

func pathsEqual(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	return strings.EqualFold(ca, cb)
}

// Save 将配置深拷贝并加密敏感凭据后保存至 ~/.hopsock/hopsock.json。
func Save(cfg AppConfig) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveToFile(path, cfg)
}

// SaveToFile 深拷贝配置、加密敏感凭据并使用 0700 目录与 0600 临时文件原子写入。
func SaveToFile(path string, cfg AppConfig) error {
	toSave := cfg.Clone()
	toSave.Normalize()
	if err := encryptConfigSecrets(&toSave); err != nil {
		return fmt.Errorf("failed to encrypt credentials: %w", err)
	}

	data, err := json.MarshalIndent(toSave, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	data = append(data, '\n')

	saveMu.Lock()
	defer saveMu.Unlock()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(dir, "hopsock-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp config file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	_ = tmpFile.Chmod(0o600)
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to write temp config file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("failed to sync temp config file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp config file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to replace config file: %w", err)
	}
	cleanupTmp = false
	return nil
}
