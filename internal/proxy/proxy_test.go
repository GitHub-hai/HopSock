package proxy

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"hopsock/internal/config"
)

func startLocalEcho(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen echo: %v", err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_, _ = io.Copy(conn, conn)
			}(c)
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().String()
}

func TestMixedProxyProtocols(t *testing.T) {
	echoAddr := startLocalEcho(t)
	echoHost, echoPortStr, _ := net.SplitHostPort(echoAddr)
	echoPort, _ := strconv.Atoi(echoPortStr)

	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok-http")
	}))
	defer httpTarget.Close()

	directDial := (&net.Dialer{Timeout: 5 * time.Second}).DialContext
	srv, err := Start("127.0.0.1", 0, config.ProtoMixed, directDial, nil)
	if err != nil {
		t.Fatalf("Start mixed proxy failed: %v", err)
	}
	defer srv.Close()

	proxyAddr := srv.Addr()

	t.Run("SOCKS5_IPv4_and_Domain", func(t *testing.T) {
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatalf("dial proxy: %v", err)
		}
		defer c.Close()

		// 握手
		_, _ = c.Write([]byte{0x05, 0x01, 0x00})
		var authResp [2]byte
		if _, err := io.ReadFull(c, authResp[:]); err != nil || authResp != [2]byte{0x05, 0x00} {
			t.Fatalf("socks5 auth failed: %v %v", authResp, err)
		}

		// CONNECT 域名 localhost:echoPort
		domain := []byte("localhost")
		req := []byte{0x05, 0x01, 0x00, 0x03, byte(len(domain))}
		req = append(req, domain...)
		var pb [2]byte
		binary.BigEndian.PutUint16(pb[:], uint16(echoPort))
		req = append(req, pb[:]...)
		_, _ = c.Write(req)

		var rep [10]byte
		if _, err := io.ReadFull(c, rep[:]); err != nil || rep[1] != 0x00 {
			t.Fatalf("socks5 connect failed: %v %v", rep, err)
		}

		_, _ = c.Write([]byte("ping-s5"))
		buf := make([]byte, 7)
		if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "ping-s5" {
			t.Fatalf("socks5 echo mismatch: %q %v", buf, err)
		}
	})

	t.Run("SOCKS4", func(t *testing.T) {
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatalf("dial proxy: %v", err)
		}
		defer c.Close()

		ip := net.ParseIP(echoHost).To4()
		req := []byte{0x04, 0x01, byte(echoPort >> 8), byte(echoPort), ip[0], ip[1], ip[2], ip[3], 'u', 0x00}
		_, _ = c.Write(req)

		var rep [8]byte
		if _, err := io.ReadFull(c, rep[:]); err != nil || rep[1] != 0x5A {
			t.Fatalf("socks4 connect failed: %v %v", rep, err)
		}

		_, _ = c.Write([]byte("ping-s4"))
		buf := make([]byte, 7)
		if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "ping-s4" {
			t.Fatalf("socks4 echo mismatch: %q %v", buf, err)
		}
	})

	t.Run("SOCKS4a", func(t *testing.T) {
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatalf("dial proxy: %v", err)
		}
		defer c.Close()

		req := []byte{0x04, 0x01, byte(echoPort >> 8), byte(echoPort), 0, 0, 0, 1, 0x00}
		req = append(req, []byte("localhost\x00")...)
		_, _ = c.Write(req)

		var rep [8]byte
		if _, err := io.ReadFull(c, rep[:]); err != nil || rep[1] != 0x5A {
			t.Fatalf("socks4a connect failed: %v %v", rep, err)
		}

		_, _ = c.Write([]byte("ping-4a"))
		buf := make([]byte, 7)
		if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "ping-4a" {
			t.Fatalf("socks4a echo mismatch: %q %v", buf, err)
		}
	})

	t.Run("HTTP_Forward", func(t *testing.T) {
		proxyURL, _ := url.Parse("http://" + proxyAddr)
		client := &http.Client{
			Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)},
			Timeout:   5 * time.Second,
		}
		resp, err := client.Get(httpTarget.URL)
		if err != nil {
			t.Fatalf("http proxy get failed: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if string(body) != "ok-http" {
			t.Fatalf("http body mismatch: %q", body)
		}
	})

	t.Run("HTTP_CONNECT_Tunnel", func(t *testing.T) {
		c, err := net.DialTimeout("tcp", proxyAddr, 3*time.Second)
		if err != nil {
			t.Fatalf("dial proxy: %v", err)
		}
		defer c.Close()

		_, _ = io.WriteString(c, "CONNECT "+echoAddr+" HTTP/1.1\r\nHost: "+echoAddr+"\r\n\r\n")
		buf := make([]byte, 64)
		n, err := c.Read(buf)
		if err != nil || n == 0 || string(buf[:12]) != "HTTP/1.1 200" {
			t.Fatalf("http connect failed: %q %v", string(buf[:n]), err)
		}

		_, _ = c.Write([]byte("tunnel-ok"))
		rb := make([]byte, 9)
		if _, err := io.ReadFull(c, rb); err != nil || string(rb) != "tunnel-ok" {
			t.Fatalf("http connect echo mismatch: %q %v", rb, err)
		}
	})

	// 关闭后监听端口应当已释放
	srv.Close()
	if c, err := net.DialTimeout("tcp", proxyAddr, 300*time.Millisecond); err == nil {
		_ = c.Close()
		t.Fatalf("expected listener closed after Close()")
	}
}

func TestFilterIPv4Addrs(t *testing.T) {
	got := filterIPv4Addrs([]net.IP{
		net.ParseIP("0.0.0.0"),
		net.ParseIP("169.254.12.34"),
		net.ParseIP("::1"),
		net.ParseIP("fe80::1"),
		net.ParseIP("192.168.1.20"),
		net.ParseIP("10.0.0.5"),
		net.ParseIP("192.168.1.20"),
	})

	if len(got) != 3 || got[0] != "127.0.0.1" || got[1] != "10.0.0.5" || got[2] != "192.168.1.20" {
		t.Fatalf("unexpected filtered IPv4 addrs: %v", got)
	}
}

func TestBindListenersAndMultiListenerServer(t *testing.T) {
	// 占用一个空闲端口上的 127.0.0.1
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	defer ln.Close()

	// 场景一：127.0.0.1 被占用 -> failed + 端口已被占用
	listeners, report := BindListeners("127.0.0.1", port)
	if len(listeners) != 0 || report.Status != "failed" || len(report.Failed) != 1 || report.Failed[0].ReasonCode != "in_use" {
		CloseListeners(listeners)
		t.Fatalf("expected failed in_use report, got listeners=%d report=%+v", len(listeners), report)
	}

	// 场景二模拟：同时绑定 127.0.0.1 (已占) 与 127.0.0.2/可用地址（或使用多网卡真实 IP）
	// 找一个当前主机额外可用的地址（如 127.0.0.2 在 Windows/Linux 回环上可绑定，若不可用则跳过部分成功测试并测双成功）
	testLn, err2 := net.Listen("tcp", "127.0.0.2:0")
	if err2 == nil {
		_ = testLn.Close()
		partListeners, partReport := BindListenersOnAddrs("0.0.0.0", []string{"127.0.0.1", "127.0.0.2"}, port)
		if partReport.Status != "partial" || len(partListeners) != 1 || len(partReport.Succeeded) != 1 || len(partReport.Failed) != 1 {
			CloseListeners(partListeners)
			t.Fatalf("expected partial bind report, got listeners=%d report=%+v", len(partListeners), partReport)
		}

		echoAddr := startLocalEcho(t)
		_, echoPortStr, _ := net.SplitHostPort(echoAddr)
		echoPort, _ := strconv.Atoi(echoPortStr)
		directDial := (&net.Dialer{Timeout: 3 * time.Second}).DialContext

		srv, srvErr := StartWithListeners(partListeners, config.ProtoSOCKS5, directDial, nil)
		if srvErr != nil {
			CloseListeners(partListeners)
			t.Fatalf("StartWithListeners failed: %v", srvErr)
		}

		// 验证成功监听的 127.0.0.2:port 代理转发可用
		c, dialErr := net.DialTimeout("tcp", partReport.Succeeded[0], 3*time.Second)
		if dialErr != nil {
			srv.Close()
			t.Fatalf("dial partial listener %s failed: %v", partReport.Succeeded[0], dialErr)
		}
		_, _ = c.Write([]byte{0x05, 0x01, 0x00})
		var authResp [2]byte
		if _, err := io.ReadFull(c, authResp[:]); err != nil || authResp != [2]byte{0x05, 0x00} {
			_ = c.Close()
			srv.Close()
			t.Fatalf("socks5 auth on partial listener failed: %v %v", authResp, err)
		}
		ip := net.ParseIP("127.0.0.1").To4()
		req := []byte{0x05, 0x01, 0x00, 0x01, ip[0], ip[1], ip[2], ip[3], byte(echoPort >> 8), byte(echoPort)}
		_, _ = c.Write(req)
		var rep [10]byte
		if _, err := io.ReadFull(c, rep[:]); err != nil || rep[1] != 0x00 {
			_ = c.Close()
			srv.Close()
			t.Fatalf("socks5 connect on partial listener failed: %v %v", rep, err)
		}
		_, _ = c.Write([]byte("multi-ok"))
		rb := make([]byte, 8)
		if _, err := io.ReadFull(c, rb); err != nil || string(rb) != "multi-ok" {
			_ = c.Close()
			srv.Close()
			t.Fatalf("socks5 echo on partial listener mismatch: %q %v", rb, err)
		}
		_ = c.Close()

		// 关闭后端口应完全释放
		srv.Close()
		if reLn, reErr := net.Listen("tcp", partReport.Succeeded[0]); reErr != nil {
			t.Fatalf("expected %s released after srv.Close(): %v", partReport.Succeeded[0], reErr)
		} else {
			_ = reLn.Close()
		}
	}
}

func TestHTTPProxyRejectsOriginFormRequest(t *testing.T) {
	directDial := (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	srv, err := Start("127.0.0.1", 0, config.ProtoHTTP, directDial, nil)
	if err != nil {
		t.Fatalf("Start HTTP proxy failed: %v", err)
	}
	defer srv.Close()

	// 模拟浏览器跨站 / DNS Rebinding 直接向本地代理发送 origin-form 请求
	resp, err := http.Get("http://" + srv.Addr() + "/admin")
	if err != nil {
		t.Fatalf("HTTP GET origin-form failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for origin-form proxy request, got %d", resp.StatusCode)
	}
}

func TestProxyAuthSOCKS5AndHTTP(t *testing.T) {
	echoAddr := startLocalEcho(t)
	echoHost, echoPortStr, _ := net.SplitHostPort(echoAddr)
	echoPort, _ := strconv.Atoi(echoPortStr)
	directDial := (&net.Dialer{Timeout: 3 * time.Second}).DialContext

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv, err := StartWithOptions([]net.Listener{ln}, config.ProtoMixed, directDial, nil, ServerOptions{
		Auth: ProxyAuth{Username: "alice", Password: "s3cret"},
	})
	if err != nil {
		_ = ln.Close()
		t.Fatalf("StartWithOptions failed: %v", err)
	}
	defer srv.Close()

	// 1. SOCKS5 仅请求 NO AUTH 应被拒绝 (0xFF)
	c1, err := net.DialTimeout("tcp", srv.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_, _ = c1.Write([]byte{0x05, 0x01, 0x00})
	var r1 [2]byte
	if _, err := io.ReadFull(c1, r1[:]); err != nil || r1 != [2]byte{0x05, 0xFF} {
		_ = c1.Close()
		t.Fatalf("expected SOCKS5 NO AUTH rejected (05 ff), got %x err=%v", r1, err)
	}
	_ = c1.Close()

	// 2. SOCKS5 正确用户名密码 (0x02) 认证通过并能转发
	c2, err := net.DialTimeout("tcp", srv.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c2.Close()
	_, _ = c2.Write([]byte{0x05, 0x01, 0x02})
	var m2 [2]byte
	if _, err := io.ReadFull(c2, m2[:]); err != nil || m2 != [2]byte{0x05, 0x02} {
		t.Fatalf("expected SOCKS5 method 0x02, got %x err=%v", m2, err)
	}
	authReq := []byte{0x01, 5, 'a', 'l', 'i', 'c', 'e', 6, 's', '3', 'c', 'r', 'e', 't'}
	_, _ = c2.Write(authReq)
	var a2 [2]byte
	if _, err := io.ReadFull(c2, a2[:]); err != nil || a2 != [2]byte{0x01, 0x00} {
		t.Fatalf("expected SOCKS5 user/pass success (01 00), got %x err=%v", a2, err)
	}
	ip := net.ParseIP(echoHost).To4()
	_, _ = c2.Write([]byte{0x05, 0x01, 0x00, 0x01, ip[0], ip[1], ip[2], ip[3], byte(echoPort >> 8), byte(echoPort)})
	var rep [10]byte
	if _, err := io.ReadFull(c2, rep[:]); err != nil || rep[1] != 0x00 {
		t.Fatalf("expected SOCKS5 connect success, got %x err=%v", rep, err)
	}
	_, _ = c2.Write([]byte("auth-ok"))
	rb := make([]byte, 7)
	if _, err := io.ReadFull(c2, rb); err != nil || string(rb) != "auth-ok" {
		t.Fatalf("echo mismatch: %q err=%v", rb, err)
	}

	// 3. HTTP 未带 Proxy-Authorization 返回 407
	httpTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "authed-http")
	}))
	defer httpTarget.Close()

	noAuthProxy, _ := url.Parse("http://" + srv.Addr())
	clNoAuth := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(noAuthProxy)}, Timeout: 3 * time.Second}
	resp407, err := clNoAuth.Get(httpTarget.URL)
	if err != nil {
		t.Fatalf("http get without auth failed: %v", err)
	}
	_ = resp407.Body.Close()
	if resp407.StatusCode != http.StatusProxyAuthRequired {
		t.Fatalf("expected 407 Proxy Authentication Required, got %d", resp407.StatusCode)
	}

	// 4. HTTP 带正确凭据成功返回 200
	authProxy, _ := url.Parse("http://alice:s3cret@" + srv.Addr())
	clAuth := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(authProxy)}, Timeout: 3 * time.Second}
	resp200, err := clAuth.Get(httpTarget.URL)
	if err != nil {
		t.Fatalf("http get with auth failed: %v", err)
	}
	defer resp200.Body.Close()
	body, _ := io.ReadAll(resp200.Body)
	if resp200.StatusCode != http.StatusOK || string(body) != "authed-http" {
		t.Fatalf("expected 200 authed-http, got status=%d body=%q", resp200.StatusCode, string(body))
	}
}

func TestProxyMaxConnsLimit(t *testing.T) {
	directDial := (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv, err := StartWithOptions([]net.Listener{ln}, config.ProtoSOCKS5, directDial, nil, ServerOptions{
		MaxConns: 2,
	})
	if err != nil {
		_ = ln.Close()
		t.Fatalf("StartWithOptions failed: %v", err)
	}
	defer srv.Close()

	// 占满 2 个并发连接（停在握手前读等待）
	c1, err := net.DialTimeout("tcp", srv.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial c1: %v", err)
	}
	defer c1.Close()
	c2, err := net.DialTimeout("tcp", srv.Addr(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial c2: %v", err)
	}
	defer c2.Close()

	// 第 3 个连接应被立即关闭（EOF 或连接重置）
	time.Sleep(40 * time.Millisecond)
	c3, err := net.DialTimeout("tcp", srv.Addr(), 2*time.Second)
	if err == nil {
		defer c3.Close()
		_ = c3.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		_, _ = c3.Write([]byte{0x05, 0x01, 0x00})
		var buf [2]byte
		_, rErr := io.ReadFull(c3, buf[:])
		if rErr == nil || strings.Contains(rErr.Error(), "i/o timeout") {
			t.Fatalf("expected 3rd connection closed due to MaxConns=2, got read=%x err=%v", buf, rErr)
		}
	}
}
