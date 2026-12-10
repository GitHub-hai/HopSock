package proxy

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"time"
)

const (
	socks5Ver         = 0x05
	socks5AuthNone    = 0x00
	socks5AuthNoMatch = 0xFF
	socks5CmdConnect  = 0x01
	socks5AtypIPv4    = 0x01
	socks5AtypDomain  = 0x03
	socks5AtypIPv6    = 0x04
)

func handleSOCKS5(ctx context.Context, conn *peekConn, dial DialFunc, onLog LogFunc) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))

	// 1. 握手：VER + NMETHODS + METHODS
	var hdr [2]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return
	}
	if hdr[0] != socks5Ver {
		return
	}
	methods := make([]byte, int(hdr[1]))
	if _, err := io.ReadFull(conn, methods); err != nil {
		return
	}

	hasNoAuth := false
	for _, m := range methods {
		if m == socks5AuthNone {
			hasNoAuth = true
			break
		}
	}
	if !hasNoAuth {
		_, _ = conn.Write([]byte{socks5Ver, socks5AuthNoMatch})
		return
	}
	if _, err := conn.Write([]byte{socks5Ver, socks5AuthNone}); err != nil {
		return
	}

	// 2. 请求：VER + CMD + RSV + ATYP + DST.ADDR + DST.PORT
	var req [4]byte
	if _, err := io.ReadFull(conn, req[:]); err != nil {
		return
	}
	if req[0] != socks5Ver {
		return
	}
	if req[1] != socks5CmdConnect {
		_, _ = conn.Write([]byte{socks5Ver, 0x07, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	var host string
	switch req[3] {
	case socks5AtypIPv4:
		var ip [4]byte
		if _, err := io.ReadFull(conn, ip[:]); err != nil {
			return
		}
		host = net.IP(ip[:]).String()
	case socks5AtypDomain:
		var l [1]byte
		if _, err := io.ReadFull(conn, l[:]); err != nil {
			return
		}
		domain := make([]byte, int(l[0]))
		if _, err := io.ReadFull(conn, domain); err != nil {
			return
		}
		host = string(domain)
	case socks5AtypIPv6:
		var ip [16]byte
		if _, err := io.ReadFull(conn, ip[:]); err != nil {
			return
		}
		host = net.IP(ip[:]).String()
	default:
		_, _ = conn.Write([]byte{socks5Ver, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	var portBuf [2]byte
	if _, err := io.ReadFull(conn, portBuf[:]); err != nil {
		return
	}
	port := binary.BigEndian.Uint16(portBuf[:])
	target := net.JoinHostPort(host, strconv.Itoa(int(port)))

	_ = conn.SetDeadline(time.Time{})

	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	remote, err := dial(dialCtx, "tcp", target)
	cancel()
	if err != nil {
		rep := byte(0x01)
		if errors.Is(err, context.DeadlineExceeded) {
			rep = 0x04
		}
		_, _ = conn.Write([]byte{socks5Ver, rep, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		if onLog != nil {
			onLog("warn", "SOCKS5 dial failed ("+target+"): "+err.Error())
		}
		return
	}
	defer remote.Close()

	if _, err := conn.Write([]byte{socks5Ver, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0}); err != nil {
		return
	}

	relay(conn, remote)
}
