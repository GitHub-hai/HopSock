package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	ExportAppName = "hopsock"
	ExportVersion = 1
)

// ExportedHop 为单隧道导出文件中脱敏后的跳板节点结构（剥离 id、saved_host_id 及所有密码）。
type ExportedHop struct {
	Host       string   `json:"host"`
	Port       int      `json:"port"`
	Username   string   `json:"username"`
	AuthType   AuthType `json:"auth_type"`
	Password   string   `json:"password"`
	KeyPath    string   `json:"key_path"`
	Passphrase string   `json:"passphrase"`
}

// ExportedTunnel 为单隧道导出结构（不含本机内部 ID）。
type ExportedTunnel struct {
	Name       string        `json:"name"`
	ListenAddr string        `json:"listen_addr"`
	ListenPort int           `json:"listen_port"`
	Protocol   ProtocolType  `json:"protocol"`
	Hops       []ExportedHop `json:"hops"`
}

// TunnelExportFile 为 HopSock 标准单隧道导出文件格式。
type TunnelExportFile struct {
	App     string         `json:"app"`
	Version int            `json:"version"`
	Tunnel  ExportedTunnel `json:"tunnel"`
}

// BuildExportPayload 将单条隧道严格脱敏（清空 password/passphrase/key_path，剥离 id 与 saved_host_id）并序列化为 JSON。
func BuildExportPayload(t TunnelConfig) ([]byte, error) {
	t.Normalize(1)

	hops := make([]ExportedHop, 0, len(t.Hops))
	for _, h := range t.Hops {
		hops = append(hops, ExportedHop{
			Host:       h.Host,
			Port:       h.Port,
			Username:   h.Username,
			AuthType:   h.AuthType,
			Password:   "",
			KeyPath:    "", // 不泄露导出者的本机私钥路径与用户名
			Passphrase: "",
		})
	}

	doc := TunnelExportFile{
		App:     ExportAppName,
		Version: ExportVersion,
		Tunnel: ExportedTunnel{
			Name:       t.Name,
			ListenAddr: t.ListenAddr,
			ListenPort: t.ListenPort,
			Protocol:   t.Protocol,
			Hops:       hops,
		},
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal export payload: %w", err)
	}
	return append(data, '\n'), nil
}

// ParseImportPayload 解析并校验 HopSock 单隧道导出文件，生成全新唯一 ID，并二次兜底清空密码。
func ParseImportPayload(data []byte) (TunnelConfig, bool, error) {
	var doc TunnelExportFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return TunnelConfig{}, false, fmt.Errorf("invalid JSON format: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(doc.App), ExportAppName) || doc.Version < 1 {
		return TunnelConfig{}, false, errors.New("invalid HopSock tunnel export file")
	}
	if len(doc.Tunnel.Hops) == 0 {
		return TunnelConfig{}, false, errors.New("export file contains no SSH hops")
	}
	if doc.Tunnel.ListenPort < 1 || doc.Tunnel.ListenPort > 65535 {
		return TunnelConfig{}, false, errors.New("invalid listen port in export file (must be 1..65535)")
	}

	now := time.Now().UnixNano()
	tunID := fmt.Sprintf("tunnel-%d", now)

	hops := make([]HopConfig, 0, len(doc.Tunnel.Hops))
	hasPasswordAuth := false
	for i, eh := range doc.Tunnel.Hops {
		authType := eh.AuthType
		if authType != AuthKey {
			authType = AuthPassword
			hasPasswordAuth = true
		}
		hops = append(hops, HopConfig{
			ID:          fmt.Sprintf("hop-%d-%d", now, i+1),
			SavedHostID: "",
			Host:        strings.TrimSpace(eh.Host),
			Port:        eh.Port,
			Username:    strings.TrimSpace(eh.Username),
			AuthType:    authType,
			Password:    "", // 二次兜底强制清空
			KeyPath:     "", // 二次兜底强制清空（防止导入外部不可信文件路径）
			Passphrase:  "", // 二次兜底强制清空
		})
	}

	tun := TunnelConfig{
		ID:         tunID,
		Name:       strings.TrimSpace(doc.Tunnel.Name),
		ListenAddr: doc.Tunnel.ListenAddr,
		ListenPort: doc.Tunnel.ListenPort,
		Protocol:   doc.Tunnel.Protocol,
		Hops:       hops,
	}
	tun.Normalize(1)
	return tun, hasPasswordAuth, nil
}
