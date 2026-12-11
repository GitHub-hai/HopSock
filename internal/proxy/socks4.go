package proxy

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"time"
)

const (
	socks4Ver        = 0x04
	socks4CmdConnect = 0x01
	socks4Granted    = 0x5A
	socks4Rejected   = 0x5B
)

func handleSOCKS4(ctx context.Context, conn *peekConn, dial DialFunc, onLog LogFunc, auth ProxyAuth) {
	defer conn.Close()
	if auth.Enabled() {
		_, _ = conn.Write([]byte{0x00, socks4Rejected, 0, 0, 0, 0, 0, 0})
		if onLog != nil {
			onLog("warn", "Rejected SOCKS4 connection because proxy authentication is enabled (use SOCKS5 or HTTP)")
		}
		return
	}
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	// VN(1) + CD(1) + DSTPORT(2) + DSTIP(4)
	var hdr [8]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return
	}
	if hdr[0] != socks4Ver || hdr[1] != socks4CmdConnect {
		_, _ = conn.Write([]byte{0x00, socks4Rejected, 0, 0, 0, 0, 0, 0})
		return
	}

	port := binary.BigEndian.Uint16(hdr[2:4])
	ip := hdr[4:8]

	// 读取 NUL 结尾的 USERID
	if _, err := readNullTerminated(conn, 256); err != nil {
		return
	}

	var host string
	// SOCKS4a：当 DSTIP 为 0.0.0.x (x != 0) 时，继续读取 NUL 结尾域名
	if ip[0] == 0 && ip[1] == 0 && ip[2] == 0 && ip[3] != 0 {
		domain, err := readNullTerminated(conn, 512)
		if err != nil || domain == "" {
			_, _ = conn.Write([]byte{0x00, socks4Rejected, 0, 0, 0, 0, 0, 0})
			return
		}
		host = domain
	} else {
		host = net.IP(ip).String()
	}

	target := net.JoinHostPort(host, strconv.Itoa(int(port)))
	_ = conn.SetDeadline(time.Time{})

	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	remote, err := dial(dialCtx, "tcp", target)
	cancel()
	if err != nil {
		_, _ = conn.Write([]byte{0x00, socks4Rejected, 0, 0, 0, 0, 0, 0})
		if onLog != nil {
			onLog("warn", "SOCKS4 dial failed ("+target+"): "+err.Error())
		}
		return
	}
	defer remote.Close()

	if _, err := conn.Write([]byte{0x00, socks4Granted, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}

	relay(conn, remote)
}

func readNullTerminated(r io.Reader, maxLen int) (string, error) {
	buf := make([]byte, 0, 64)
	var b [1]byte
	for len(buf) < maxLen {
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return "", err
		}
		if b[0] == 0x00 {
			return string(buf), nil
		}
		buf = append(buf, b[0])
	}
	return "", io.ErrShortBuffer
}
