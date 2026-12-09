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

// HopConfig 描述单个 SSH 跳板节点配置。
type HopConfig struct {
	ID         string   `json:"id"`
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	Username   string   `json:"username"`
	AuthType   AuthType `json:"authType"`
	Password   string   `json:"password"`
	KeyPath    string   `json:"keyPath"`
	Passphrase string   `json:"passphrase"`
}

// AppConfig 描述 HopSock 全局配置。
type AppConfig struct {
	ListenAddr string       `json:"listenAddr"`
	ListenPort int          `json:"listenPort"`
	Protocol   ProtocolType `json:"protocol"`
	Hops       []HopConfig  `json:"hops"`
}

var saveMu sync.Mutex

// ConfigPath 返回与当前可执行文件同目录的 hopsock.json 绝对路径。
func ConfigPath() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("解析可执行文件路径失败: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	dir := filepath.Dir(exePath)
	return filepath.Join(dir, "hopsock.json"), nil
}

// DefaultConfig 返回首次运行时的默认配置（包含 1 个默认跳板节点）。
func DefaultConfig() AppConfig {
	return AppConfig{
		ListenAddr: "127.0.0.1",
		ListenPort: 10808,
		Protocol:   ProtoMixed,
		Hops: []HopConfig{
			{
				ID:       "hop-1",
				Host:     "",
				Port:     22,
				Username: "root",
				AuthType: AuthPassword,
			},
		},
	}
}

// Normalize 对配置进行默认值兜底与字段规范化。
func (c *AppConfig) Normalize() {
	addr := strings.TrimSpace(c.ListenAddr)
	if addr != "0.0.0.0" {
		addr = "127.0.0.1"
	}
	c.ListenAddr = addr

	if c.ListenPort <= 0 || c.ListenPort > 65535 {
		c.ListenPort = 10808
	}

	switch c.Protocol {
	case ProtoMixed, ProtoSOCKS5, ProtoHTTP, ProtoSOCKS4:
	default:
		c.Protocol = ProtoMixed
	}

	if len(c.Hops) == 0 {
		c.Hops = DefaultConfig().Hops
		return
	}

	for i := range c.Hops {
		h := &c.Hops[i]
		h.ID = strings.TrimSpace(h.ID)
		if h.ID == "" {
			h.ID = fmt.Sprintf("hop-%d", i+1)
		}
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

// ValidateForConnect 在启动隧道前校验所有必填项与端口范围。
func (c AppConfig) ValidateForConnect() error {
	if c.ListenPort < 1 || c.ListenPort > 65535 {
		return fmt.Errorf("本地监听端口必须在 1~65535 之间")
	}
	if len(c.Hops) == 0 {
		return fmt.Errorf("请至少添加 1 个 SSH 跳板节点")
	}
	for i, h := range c.Hops {
		idx := i + 1
		if strings.TrimSpace(h.Host) == "" {
			return fmt.Errorf("第 #%d 跳的主机 IP / 域名不能为空", idx)
		}
		if h.Port < 1 || h.Port > 65535 {
			return fmt.Errorf("第 #%d 跳的 SSH 端口必须在 1~65535 之间", idx)
		}
		if strings.TrimSpace(h.Username) == "" {
			return fmt.Errorf("第 #%d 跳的用户名不能为空", idx)
		}
		if h.AuthType == AuthKey && strings.TrimSpace(h.KeyPath) == "" {
			return fmt.Errorf("第 #%d 跳已选择私钥认证，请指定私钥文件路径", idx)
		}
	}
	return nil
}

// Load 从可执行文件同目录的 hopsock.json 读取配置；若不存在则自动创建默认配置。
func Load() (AppConfig, string, error) {
	path, err := ConfigPath()
	if err != nil {
		def := DefaultConfig()
		return def, "", err
	}
	cfg, err := LoadFromFile(path)
	return cfg, path, err
}

// LoadFromFile 从指定路径加载配置；文件不存在时自动生成默认配置文件。
func LoadFromFile(path string) (AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			def := DefaultConfig()
			if saveErr := SaveToFile(path, def); saveErr != nil {
				return def, fmt.Errorf("初始化默认配置文件失败: %w", saveErr)
			}
			return def, nil
		}
		def := DefaultConfig()
		return def, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		def := DefaultConfig()
		return def, fmt.Errorf("解析配置文件失败: %w", err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save 将配置保存至可执行文件同目录的 hopsock.json。
func Save(cfg AppConfig) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	return SaveToFile(path, cfg)
}

// SaveToFile 使用互斥锁与临时文件原子写入指定路径。
func SaveToFile(path string, cfg AppConfig) error {
	cfg.Normalize()

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	data = append(data, '\n')

	saveMu.Lock()
	defer saveMu.Unlock()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("写入临时配置文件失败: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("替换配置文件失败: %w", err)
	}
	return nil
}
