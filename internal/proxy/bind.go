package proxy

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// BindError 描述单个监听地址绑定失败的详情。
type BindError struct {
	Addr       string `json:"addr"`
	Reason     string `json:"reason"`
	ReasonCode string `json:"reason_code,omitempty"`
}

// BindReport 汇总本地代理端口在单地址或 0.0.0.0 多网卡模式下的绑定结果。
type BindReport struct {
	TunnelID   string      `json:"tunnel_id"`
	TunnelName string      `json:"tunnel_name"`
	ListenAddr string      `json:"listen_addr"`
	ListenPort int         `json:"listen_port"`
	Status     string      `json:"status"` // "ok" | "partial" | "failed"
	Succeeded  []string    `json:"succeeded"`
	Failed     []BindError `json:"failed"`
}

// ClassifyBindError 将系统级 net.Listen 错误归类为人性化中文原因与前端多语言代码。
func ClassifyBindError(err error) (reason, code string) {
	if err == nil {
		return "", ""
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "only one usage of each socket address"):
		return "address already in use", "in_use"
	case strings.Contains(msg, "permission denied") ||
		strings.Contains(msg, "access is denied") ||
		strings.Contains(msg, "forbidden by its access permissions"):
		return "permission denied", "permission"
	case strings.Contains(msg, "cannot assign requested address") ||
		strings.Contains(msg, "requested address is not valid"):
		return "address not available", "unavailable"
	default:
		return err.Error(), "other"
	}
}

// EnglishBindReason 返回用于运行日志的标准英文绑定失败原因。
func EnglishBindReason(f BindError) string {
	switch f.ReasonCode {
	case "in_use":
		return "address already in use"
	case "permission":
		return "permission denied"
	case "unavailable":
		return "address not available"
	default:
		return f.Reason
	}
}

// CollectUpIPv4Addrs 遍历已启用（FlagUp）的网络接口，提取去重后的有效 IPv4 地址（始终包含 127.0.0.1，跳过 169.254.0.0/16）。
func CollectUpIPv4Addrs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{"127.0.0.1"}
	}
	var ips []net.IP
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, addrErr := iface.Addrs()
		if addrErr != nil {
			continue
		}
		for _, addr := range addrs {
			switch v := addr.(type) {
			case *net.IPNet:
				ips = append(ips, v.IP)
			case *net.IPAddr:
				ips = append(ips, v.IP)
			}
		}
	}
	return filterIPv4Addrs(ips)
}

func filterIPv4Addrs(ips []net.IP) []string {
	seen := make(map[string]struct{})
	others := make([]string, 0, len(ips))

	for _, ip := range ips {
		if ip == nil {
			continue
		}
		v4 := ip.To4()
		if v4 == nil {
			continue
		}
		if v4.IsUnspecified() || v4.IsLinkLocalUnicast() || v4.IsLinkLocalMulticast() || v4.IsMulticast() {
			continue
		}
		s := v4.String()
		if s == "127.0.0.1" {
			seen[s] = struct{}{}
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		others = append(others, s)
	}

	sort.Strings(others)
	out := make([]string, 0, 1+len(others))
	out = append(out, "127.0.0.1")
	out = append(out, others...)
	return out
}

// BindListeners 根据监听地址绑定单个或多个网卡端口（0.0.0.0 时逐口绑定），返回成功打开的监听器列表及绑定报告。
func BindListeners(listenAddr string, listenPort int) ([]net.Listener, BindReport) {
	addr := strings.TrimSpace(listenAddr)
	if addr == "" {
		addr = "127.0.0.1"
	}

	var targetIPs []string
	if addr == "0.0.0.0" {
		targetIPs = CollectUpIPv4Addrs()
	} else {
		targetIPs = []string{addr}
	}
	return BindListenersOnAddrs(addr, targetIPs, listenPort)
}

// BindListenersOnAddrs 按指定目标 IP 列表逐个绑定 TCP 端口并生成 BindReport。
func BindListenersOnAddrs(listenAddr string, targetIPs []string, listenPort int) ([]net.Listener, BindReport) {
	report := BindReport{
		ListenAddr: listenAddr,
		ListenPort: listenPort,
		Status:     "failed",
		Succeeded:  []string{},
		Failed:     []BindError{},
	}

	if len(targetIPs) == 0 {
		report.Failed = append(report.Failed, BindError{
			Addr:       net.JoinHostPort(listenAddr, strconv.Itoa(listenPort)),
			Reason:     "no listenable network interface address found",
			ReasonCode: "unavailable",
		})
		return nil, report
	}

	portStr := strconv.Itoa(listenPort)
	listeners := make([]net.Listener, 0, len(targetIPs))

	for _, ip := range targetIPs {
		endpoint := net.JoinHostPort(ip, portStr)
		ln, err := net.Listen("tcp", endpoint)
		if err != nil {
			reason, code := ClassifyBindError(err)
			report.Failed = append(report.Failed, BindError{
				Addr:       endpoint,
				Reason:     reason,
				ReasonCode: code,
			})
			continue
		}
		listeners = append(listeners, ln)
		report.Succeeded = append(report.Succeeded, ln.Addr().String())
	}

	switch {
	case len(listeners) == 0:
		report.Status = "failed"
		return nil, report
	case len(report.Failed) > 0:
		report.Status = "partial"
	default:
		report.Status = "ok"
	}
	return listeners, report
}

// CloseListeners 安全关闭监听器切片中的所有 net.Listener。
func CloseListeners(listeners []net.Listener) {
	for _, ln := range listeners {
		if ln != nil {
			_ = ln.Close()
		}
	}
}

// FormatBindSummary 生成用于出错返回或状态栏展示的简洁错误摘要。
func FormatBindSummary(report BindReport) string {
	if len(report.Failed) == 0 {
		return ""
	}
	if report.ListenAddr != "0.0.0.0" {
		f := report.Failed[0]
		return fmt.Sprintf("listen tcp %s failed (%s)", f.Addr, f.Reason)
	}
	if report.Status == "failed" {
		return fmt.Sprintf("failed to bind any interface on 0.0.0.0:%d (%s: %s)", report.ListenPort, report.Failed[0].Addr, report.Failed[0].Reason)
	}
	return fmt.Sprintf("partially bound on 0.0.0.0:%d (%d bound / %d failed)", report.ListenPort, len(report.Succeeded), len(report.Failed))
}
