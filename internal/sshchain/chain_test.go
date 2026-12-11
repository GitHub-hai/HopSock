package sshchain

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"hopsock/internal/config"
)

type testSSHServer struct {
	addr     string
	listener net.Listener
	cfg      *ssh.ServerConfig
}

func startTestSSHServer(t *testing.T, user, password string, pubKey ssh.PublicKey) *testSSHServer {
	t.Helper()

	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate host key: %v", err)
	}
	hostSigner, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("new signer: %v", err)
	}

	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == user && string(pass) == password && password != "" {
				return nil, nil
			}
			return nil, fmt.Errorf("invalid password")
		},
		PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if pubKey != nil && c.User() == user && bytes.Equal(key.Marshal(), pubKey.Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("invalid public key")
		},
	}
	srvCfg.AddHostKey(hostSigner)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh: %v", err)
	}

	s := &testSSHServer{
		addr:     ln.Addr().String(),
		listener: ln,
		cfg:      srvCfg,
	}

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handleConn(conn)
		}
	}()

	t.Cleanup(func() {
		_ = ln.Close()
	})
	return s
}

func (s *testSSHServer) handleConn(raw net.Conn) {
	defer raw.Close()
	sshConn, chans, reqs, err := ssh.NewServerConn(raw, s.cfg)
	if err != nil {
		return
	}
	defer sshConn.Close()

	go func() {
		for req := range reqs {
			if req.WantReply {
				_ = req.Reply(true, nil)
			}
		}
	}()

	for newChan := range chans {
		if newChan.ChannelType() != "direct-tcpip" {
			_ = newChan.Reject(ssh.UnknownChannelType, "unsupported channel")
			continue
		}
		var payload struct {
			DestAddr   string
			DestPort   uint32
			OriginAddr string
			OriginPort uint32
		}
		if err := ssh.Unmarshal(newChan.ExtraData(), &payload); err != nil {
			_ = newChan.Reject(ssh.ConnectionFailed, "bad payload")
			continue
		}

		target := net.JoinHostPort(payload.DestAddr, strconv.Itoa(int(payload.DestPort)))
		remote, err := net.DialTimeout("tcp", target, 3*time.Second)
		if err != nil {
			_ = newChan.Reject(ssh.ConnectionFailed, err.Error())
			continue
		}

		ch, reqs, err := newChan.Accept()
		if err != nil {
			_ = remote.Close()
			continue
		}
		go ssh.DiscardRequests(reqs)
		go func() {
			defer ch.Close()
			defer remote.Close()
			_, _ = io.Copy(remote, ch)
		}()
		go func() {
			defer ch.Close()
			defer remote.Close()
			_, _ = io.Copy(ch, remote)
		}()
	}
}

func splitHostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	h, pStr, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	p, err := strconv.Atoi(pStr)
	if err != nil {
		t.Fatalf("atoi port: %v", err)
	}
	return h, p
}

func startEchoServer(t *testing.T) string {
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

func TestConnectMultiHopPasswordAndEncryptedKey(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	_, clientPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen client key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(clientPriv)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}

	passphrase := "hop-secret-pass"
	pemBlock, err := ssh.MarshalPrivateKeyWithPassphrase(clientPriv, "", []byte(passphrase))
	if err != nil {
		t.Fatalf("marshal private key: %v", err)
	}
	keyFile := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(pemBlock), 0o600); err != nil {
		t.Fatalf("write key file: %v", err)
	}

	hop1 := startTestSSHServer(t, "u1", "pw1", nil)
	hop2 := startTestSSHServer(t, "u2", "", signer.PublicKey())
	echoAddr := startEchoServer(t)

	h1, p1 := splitHostPort(t, hop1.addr)
	h2, p2 := splitHostPort(t, hop2.addr)

	hops := []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
		{ID: "2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthKey, KeyPath: keyFile, Passphrase: passphrase},
	}

	baseGoroutines := runtime.NumGoroutine()
	chain, err := Connect(context.Background(), hops, Options{
		DialTimeout:       5 * time.Second,
		KeepAliveInterval: 200 * time.Millisecond,
		KeepAliveTimeout:  1 * time.Second,
	})
	if err != nil {
		t.Fatalf("Connect multi-hop failed: %v", err)
	}
	if chain.HopCount() != 2 {
		t.Fatalf("expected 2 hops, got %d", chain.HopCount())
	}

	// 验证通过第2跳拨号到 echo server
	conn, err := chain.DialContext(context.Background(), "tcp", echoAddr)
	if err != nil {
		t.Fatalf("DialContext via chain failed: %v", err)
	}
	msg := []byte("hello-hopsock-chain")
	if _, err := conn.Write(msg); err != nil {
		t.Fatalf("write echo: %v", err)
	}
	buf := make([]byte, len(msg))
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatalf("read echo: %v", err)
	}
	if string(buf) != string(msg) {
		t.Fatalf("echo mismatch: got %q want %q", buf, msg)
	}
	_ = conn.Close()

	// 验证关闭后无严重 goroutine 泄漏
	chain.Close()
	chain.Close() // 幂等验证

	time.Sleep(150 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > baseGoroutines+6 {
		t.Fatalf("possible goroutine leak: before=%d after=%d", baseGoroutines, after)
	}
}

func TestConnectErrorReportsExactHopAndCleansUp(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	hop1 := startTestSSHServer(t, "u1", "pw1", nil)
	hop2 := startTestSSHServer(t, "u2", "pw2", nil)
	h1, p1 := splitHostPort(t, hop1.addr)
	h2, p2 := splitHostPort(t, hop2.addr)

	hops := []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
		{ID: "2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "wrong"},
	}

	_, err := Connect(context.Background(), hops, Options{DialTimeout: 3 * time.Second})
	if err == nil || !strings.Contains(err.Error(), "#2") {
		t.Fatalf("expected #2 hop failure error, got: %v", err)
	}
}

func TestKeepAliveRTTCallbackAndPing(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	hop1 := startTestSSHServer(t, "u1", "pw1", nil)
	h1, p1 := splitHostPort(t, hop1.addr)

	latCh := make(chan int64, 4)
	chain, err := Connect(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, Options{
		DialTimeout:       3 * time.Second,
		KeepAliveInterval: 100 * time.Millisecond,
		KeepAliveTimeout:  1 * time.Second,
		OnLatency: func(rttMs int64) {
			select {
			case latCh <- rttMs:
			default:
			}
		},
	})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	rtt, err := chain.Ping(context.Background())
	if err != nil || rtt < 0 {
		t.Fatalf("Ping failed: rtt=%d err=%v", rtt, err)
	}

	select {
	case cbRTT := <-latCh:
		if cbRTT < 0 {
			t.Fatalf("expected non-negative OnLatency callback, got %d", cbRTT)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for OnLatency callback from keepalive")
	}

	chain.Close()
	if closedRTT, err := chain.Ping(context.Background()); err == nil || closedRTT != -1 {
		t.Fatalf("expected Ping after Close to fail with -1, got rtt=%d err=%v", closedRTT, err)
	}
}

func TestProbeMultiHopSuccessAndErrorReporting(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	hop1 := startTestSSHServer(t, "u1", "pw1", nil)
	hop2 := startTestSSHServer(t, "u2", "pw2", nil)
	h1, p1 := splitHostPort(t, hop1.addr)
	h2, p2 := splitHostPort(t, hop2.addr)

	// 2 级链式拨测成功
	rttMs, err := Probe(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
		{ID: "2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "pw2"},
	}, 3*time.Second)
	if err != nil || rttMs < 0 {
		t.Fatalf("expected Probe 2-hop success, got rtt=%d err=%v", rttMs, err)
	}

	// 第 2 跳密码错误应精准定位到第 2 跳认证失败
	_, err = Probe(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
		{ID: "2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "wrong"},
	}, 3*time.Second)
	if err == nil || !strings.Contains(err.Error(), "Hop #2") || !strings.Contains(strings.ToLower(err.Error()), "authentication failed") {
		t.Fatalf("expected hop 2 auth failure message, got: %v", err)
	}

	// 第 1 跳不可达应精准定位到第 1 跳
	deadLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	deadHost, deadPort := splitHostPort(t, deadLn.Addr().String())
	_ = deadLn.Close()

	_, err = Probe(context.Background(), []config.HopConfig{
		{ID: "1", Host: deadHost, Port: deadPort, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, 2*time.Second)
	if err == nil || !strings.Contains(err.Error(), "Hop #1") {
		t.Fatalf("expected hop 1 failure message, got: %v", err)
	}
}

func TestTOFUHostKeyPinAndRejectMismatch(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	// 1. 首次连接：自动钉选服务端主机公钥
	srv1 := startTestSSHServer(t, "u1", "pw1", nil)
	h1, p1 := splitHostPort(t, srv1.addr)
	khPath := filepath.Join(t.TempDir(), "known_hosts")

	var logs []string
	cb := NewTOFUHostKeyCallback(khPath, func(level, msg string) {
		logs = append(logs, level+":"+msg)
	})

	c1, err := Connect(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, Options{
		DialTimeout:     3 * time.Second,
		HostKeyCallback: cb,
	})
	if err != nil {
		t.Fatalf("initial TOFU Connect failed: %v", err)
	}
	c1.Close()

	if _, statErr := os.Stat(khPath); statErr != nil {
		t.Fatalf("expected known_hosts created at %s: %v", khPath, statErr)
	}

	// 2. 同公钥二次连接：应通过校验
	c2, err := Connect(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, Options{
		DialTimeout:     3 * time.Second,
		HostKeyCallback: cb,
	})
	if err != nil {
		t.Fatalf("repeat Connect with pinned key failed: %v", err)
	}
	c2.Close()

	// 3. 同一 host:port 更换主机密钥（模拟 MITM）：必须拒绝连接
	srv1.listener.Close()
	_, newHostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen new host key: %v", err)
	}
	newSigner, err := ssh.NewSignerFromKey(newHostPriv)
	if err != nil {
		t.Fatalf("new signer: %v", err)
	}
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			return nil, nil
		},
	}
	srvCfg.AddHostKey(newSigner)

	ln2, err := net.Listen("tcp", fmt.Sprintf("%s:%d", h1, p1))
	if err != nil {
		t.Skipf("cannot rebind %s:%d to simulate key change: %v", h1, p1, err)
	}
	defer ln2.Close()
	go func() {
		for {
			raw, err := ln2.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				sc, _, _, err := ssh.NewServerConn(conn, srvCfg)
				if err == nil {
					_ = sc.Close()
				}
			}(raw)
		}
	}()

	_, err = Connect(context.Background(), []config.HopConfig{
		{ID: "1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, Options{
		DialTimeout:     3 * time.Second,
		HostKeyCallback: cb,
	})
	if err == nil {
		t.Fatal("expected Connect to fail on host key mismatch")
	}
}

var _ = binary.BigEndian
