package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	ExportAppName  = "hopsock"
	ExportVersion  = 1
	ExportScopeAll = "all"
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

// GlobalExportFile 为 HopSock 全局配置导出文件格式（仅含 tunnels 与 saved_hosts，不含本机外观偏好，全量脱敏）。
type GlobalExportFile struct {
	App        string         `json:"app"`
	Scope      string         `json:"scope"`
	Version    int            `json:"version"`
	ExportedAt string         `json:"exported_at"`
	Tunnels    []TunnelConfig `json:"tunnels"`
	SavedHosts []SavedHost    `json:"saved_hosts"`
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
	var doc struct {
		TunnelExportFile
		Scope string `json:"scope"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return TunnelConfig{}, false, fmt.Errorf("invalid JSON format: %w", err)
	}
	if strings.EqualFold(strings.TrimSpace(doc.App), ExportAppName) && strings.EqualFold(strings.TrimSpace(doc.Scope), ExportScopeAll) {
		return TunnelConfig{}, false, errors.New("this is a global backup file; please use Settings -> Backup -> Import All")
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

func sanitizeGlobalSlices(tunnels []TunnelConfig, savedHosts []SavedHost) ([]TunnelConfig, []SavedHost) {
	hostsOut := make([]SavedHost, 0, len(savedHosts))
	for _, sh := range savedHosts {
		sh.ID = strings.TrimSpace(sh.ID)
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
		if sh.Alias == "" && sh.Host != "" {
			sh.Alias = fmt.Sprintf("%s@%s:%d", sh.User, sh.Host, sh.Port)
		}
		sh.Password = ""
		sh.KeyPath = ""
		sh.Passphrase = ""
		hostsOut = append(hostsOut, sh)
	}

	tunnelsOut := make([]TunnelConfig, 0, len(tunnels))
	for i, t := range tunnels {
		tCopy := t
		tCopy.Hops = make([]HopConfig, len(t.Hops))
		copy(tCopy.Hops, t.Hops)
		tCopy.Normalize(i + 1)
		tCopy.ProxyPass = ""
		for hi := range tCopy.Hops {
			tCopy.Hops[hi].Password = ""
			tCopy.Hops[hi].KeyPath = ""
			tCopy.Hops[hi].Passphrase = ""
		}
		tunnelsOut = append(tunnelsOut, tCopy)
	}
	return tunnelsOut, hostsOut
}

// BuildGlobalExportPayload 将全局业务配置（全部隧道与已存跳板库）严格脱敏后序列化为 JSON，不包含本机外观偏好。
func BuildGlobalExportPayload(cfg AppConfig) ([]byte, error) {
	cloned := cfg.Clone()
	tunnels, hosts := sanitizeGlobalSlices(cloned.Tunnels, cloned.SavedHosts)

	doc := GlobalExportFile{
		App:        ExportAppName,
		Scope:      ExportScopeAll,
		Version:    ExportVersion,
		ExportedAt: time.Now().Format(time.RFC3339),
		Tunnels:    tunnels,
		SavedHosts: hosts,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal global export payload: %w", err)
	}
	return append(data, '\n'), nil
}

// ParseGlobalImportPayload 解析并校验 HopSock 全局备份文件，并在解析阶段强制清空所有密码字段。
func ParseGlobalImportPayload(data []byte) (*GlobalExportFile, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON format: %w", err)
	}

	var doc GlobalExportFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON format: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(doc.App), ExportAppName) {
		return nil, errors.New("invalid HopSock global backup file")
	}
	if !strings.EqualFold(strings.TrimSpace(doc.Scope), ExportScopeAll) {
		if _, hasTunnel := raw["tunnel"]; hasTunnel {
			return nil, errors.New("this is a single-tunnel export file; please use the single-tunnel import button instead")
		}
		return nil, errors.New("invalid HopSock global backup file: scope must be \"all\"")
	}
	if doc.Version < 1 {
		return nil, errors.New("unsupported HopSock backup version")
	}
	_, hasTunnels := raw["tunnels"]
	_, hasHosts := raw["saved_hosts"]
	if !hasTunnels && !hasHosts {
		return nil, errors.New("backup file contains neither tunnels nor saved_hosts")
	}

	doc.App = ExportAppName
	doc.Scope = ExportScopeAll
	doc.Tunnels, doc.SavedHosts = sanitizeGlobalSlices(doc.Tunnels, doc.SavedHosts)
	return &doc, nil
}

func nextUniqueID(prefix string, used map[string]struct{}, base int64, seq *int64) string {
	for {
		*seq++
		cand := fmt.Sprintf("%s-%d-%d", prefix, base, *seq)
		if _, exists := used[cand]; !exists {
			used[cand] = struct{}{}
			return cand
		}
	}
}

// MergeGlobalImport 将导入的隧道与已存跳板追加合并到现有配置，保留本地现有配置与密码，并为导入项重映射唯一 ID。
func MergeGlobalImport(current AppConfig, imported GlobalExportFile) AppConfig {
	next := current.Clone()

	usedHostIDs := make(map[string]struct{}, len(next.SavedHosts)+len(imported.SavedHosts))
	for _, sh := range next.SavedHosts {
		if id := strings.TrimSpace(sh.ID); id != "" {
			usedHostIDs[id] = struct{}{}
		}
	}
	usedTunnelIDs := make(map[string]struct{}, len(next.Tunnels)+len(imported.Tunnels))
	for _, t := range next.Tunnels {
		if id := strings.TrimSpace(t.ID); id != "" {
			usedTunnelIDs[id] = struct{}{}
		}
	}

	base := time.Now().UnixNano()
	var hostSeq, tunSeq int64

	impTunnels, impHosts := sanitizeGlobalSlices(imported.Tunnels, imported.SavedHosts)
	hostIDMap := make(map[string]string, len(impHosts))

	for _, sh := range impHosts {
		oldID := strings.TrimSpace(sh.ID)
		newID := nextUniqueID("host", usedHostIDs, base, &hostSeq)
		if oldID != "" {
			if _, mapped := hostIDMap[oldID]; !mapped {
				hostIDMap[oldID] = newID
			}
		}
		sh.ID = newID
		sh.Password = ""
		sh.KeyPath = ""
		sh.Passphrase = ""
		next.SavedHosts = append(next.SavedHosts, sh)
	}

	for _, tun := range impTunnels {
		newTunID := nextUniqueID("tunnel", usedTunnelIDs, base, &tunSeq)
		tun.ID = newTunID
		tun.ProxyPass = ""
		for hi := range tun.Hops {
			hop := &tun.Hops[hi]
			hop.ID = fmt.Sprintf("hop-%s-%d", newTunID, hi+1)
			hop.Password = ""
			hop.KeyPath = ""
			hop.Passphrase = ""
			if oldRef := strings.TrimSpace(hop.SavedHostID); oldRef != "" {
				if mapped, ok := hostIDMap[oldRef]; ok {
					hop.SavedHostID = mapped
				} else {
					hop.SavedHostID = ""
				}
			}
		}
		next.Tunnels = append(next.Tunnels, tun)
	}

	next.Normalize()
	return next
}

// OverwriteGlobalImport 用导入的隧道与已存跳板完整覆盖现有业务配置，保留本机外观偏好并二次清空所有密码。
func OverwriteGlobalImport(current AppConfig, imported GlobalExportFile) AppConfig {
	next := current.Clone()
	impTunnels, impHosts := sanitizeGlobalSlices(imported.Tunnels, imported.SavedHosts)

	validHostIDs := make(map[string]struct{}, len(impHosts))
	for i := range impHosts {
		id := strings.TrimSpace(impHosts[i].ID)
		if id == "" {
			id = fmt.Sprintf("host-%d", i+1)
		}
		if _, dup := validHostIDs[id]; dup {
			suffix := i + 1
			for {
				cand := fmt.Sprintf("%s-%d", id, suffix)
				if _, exists := validHostIDs[cand]; !exists {
					id = cand
					break
				}
				suffix++
			}
		}
		impHosts[i].ID = id
		impHosts[i].Password = ""
		impHosts[i].KeyPath = ""
		impHosts[i].Passphrase = ""
		validHostIDs[id] = struct{}{}
	}

	for ti := range impTunnels {
		impTunnels[ti].ProxyPass = ""
		for hi := range impTunnels[ti].Hops {
			hop := &impTunnels[ti].Hops[hi]
			hop.Password = ""
			hop.KeyPath = ""
			hop.Passphrase = ""
			if hop.SavedHostID != "" {
				if _, ok := validHostIDs[hop.SavedHostID]; !ok {
					hop.SavedHostID = ""
				}
			}
		}
	}

	next.SavedHosts = impHosts
	next.Tunnels = impTunnels
	next.ActiveID = ""
	next.Normalize()
	return next
}
