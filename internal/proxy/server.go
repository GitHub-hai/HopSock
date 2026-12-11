package proxy

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"hopsock/internal/config"
)

const defaultMaxProxyConns = 512

// ProxyAuth 配置本地代理可选的用户名/密码认证（为空时保持免认证）。
type ProxyAuth struct {
	Username string
	Password string
}

// Enabled 返回是否启用了本地代理认证。
func (a ProxyAuth) Enabled() bool {
	return a.Username != "" || a.Password != ""
}

// Match 使用恒定时间比较验证客户端提供的用户名与密码。
func (a ProxyAuth) Match(user, pass string) bool {
	if !a.Enabled() {
		return true
	}
	uOK := subtle.ConstantTimeCompare([]byte(user), []byte(a.Username)) == 1
	pOK := subtle.ConstantTimeCompare([]byte(pass), []byte(a.Password)) == 1
	return uOK && pOK
}

// ServerOptions 控制本地代理服务器的认证与并发连接数限制。
type ServerOptions struct {
	Auth     ProxyAuth
	MaxConns int
}

// DialFunc 定义出站 TCP 拨号器（通常绑定到 sshchain.Chain.DialContext）。
type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// LogFunc 定义代理运行日志回调。
type LogFunc func(level, msg string)

// Server 管理本地多监听器代理、协议分流以及所有活跃连接的生命周期。
type Server struct {
	listeners  []net.Listener
	httpLn     *chanListener
	httpServer *http.Server
	proto      config.ProtocolType
	auth       ProxyAuth
	connSem    chan struct{}
	lastLimitLog atomic.Int64
	dial       DialFunc
	onLog      LogFunc

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu        sync.Mutex
	conns     map[net.Conn]struct{}
	closed    bool
	closeOnce sync.Once
}

// Start 启动单地址本地多协议代理监听服务。
func Start(listenAddr string, listenPort int, proto config.ProtocolType, dial DialFunc, onLog LogFunc) (*Server, error) {
	addr := net.JoinHostPort(listenAddr, strconv.Itoa(listenPort))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen tcp %s failed: %w", addr, err)
	}
	return StartWithListeners([]net.Listener{ln}, proto, dial, onLog)
}

// StartWithListeners 基于已成功绑定的多组 net.Listener 启动本地多协议代理服务。
func StartWithListeners(listeners []net.Listener, proto config.ProtocolType, dial DialFunc, onLog LogFunc) (*Server, error) {
	return StartWithOptions(listeners, proto, dial, onLog, ServerOptions{})
}

// StartWithOptions 基于自定义选项（认证与最大并发连接数）启动本地多协议代理服务。
func StartWithOptions(listeners []net.Listener, proto config.ProtocolType, dial DialFunc, onLog LogFunc, opts ServerOptions) (*Server, error) {
	if len(listeners) == 0 {
		return nil, errors.New("at least 1 local listener is required")
	}

	maxConns := opts.MaxConns
	if maxConns <= 0 {
		maxConns = defaultMaxProxyConns
	}

	ctx, cancel := context.WithCancel(context.Background())
	httpLn := newChanListener(listeners[0].Addr())
	httpSrv := &http.Server{
		Handler:           newHTTPHandler(ctx, dial, onLog, opts.Auth),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}

	s := &Server{
		listeners:  listeners,
		httpLn:     httpLn,
		httpServer: httpSrv,
		proto:      proto,
		auth:       opts.Auth,
		connSem:    make(chan struct{}, maxConns),
		dial:       dial,
		onLog:      onLog,
		ctx:        ctx,
		cancel:     cancel,
		conns:      make(map[net.Conn]struct{}),
	}

	s.wg.Add(1 + len(listeners))
	go func() {
		defer s.wg.Done()
		_ = httpSrv.Serve(httpLn)
	}()
	for _, ln := range listeners {
		l := ln
		go func() {
			defer s.wg.Done()
			s.acceptLoop(l)
		}()
	}

	return s, nil
}

// Addr 返回首个监听地址（单地址模式或测试使用）。
func (s *Server) Addr() string {
	if len(s.listeners) == 0 || s.listeners[0] == nil {
		return ""
	}
	return s.listeners[0].Addr().String()
}

// Addrs 返回当前服务管理的所有监听地址字符串。
func (s *Server) Addrs() []string {
	out := make([]string, 0, len(s.listeners))
	for _, ln := range s.listeners {
		if ln != nil {
			out = append(out, ln.Addr().String())
		}
	}
	return out
}

func (s *Server) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		select {
		case s.connSem <- struct{}{}:
		default:
			_ = conn.Close()
			now := time.Now().Unix()
			prev := s.lastLimitLog.Load()
			if now-prev >= 5 && s.lastLimitLog.CompareAndSwap(prev, now) && s.onLog != nil {
				s.onLog("warn", fmt.Sprintf("Proxy concurrent connection limit (%d) reached; dropping incoming connection", cap(s.connSem)))
			}
			continue
		}
		if !s.trackConn(conn) {
			<-s.connSem
			_ = conn.Close()
			return
		}

		tc := &trackedConn{Conn: conn}
		tc.onClose = func() {
			s.untrackConn(tc)
			<-s.connSem
			s.wg.Done()
		}

		// Replace map key from raw conn to tc before starting dispatch
		s.mu.Lock()
		delete(s.conns, conn)
		if s.closed {
			s.mu.Unlock()
			<-s.connSem
			_ = conn.Close()
			return
		}
		s.conns[tc] = struct{}{}
		s.mu.Unlock()

		s.wg.Add(2)
		go func(c *trackedConn) {
			defer s.wg.Done()
			s.dispatch(c)
		}(tc)
	}
}

func (s *Server) dispatch(raw net.Conn) {
	pc := newPeekConn(raw)

	switch s.proto {
	case config.ProtoSOCKS5:
		handleSOCKS5(s.ctx, pc, s.dial, s.onLog, s.auth)
	case config.ProtoSOCKS4:
		handleSOCKS4(s.ctx, pc, s.dial, s.onLog, s.auth)
	case config.ProtoHTTP:
		if !s.httpLn.Enqueue(pc) {
			_ = pc.Close()
		}
	default: // Mixed: 根据首字节自动分流
		_ = pc.SetReadDeadline(time.Now().Add(10 * time.Second))
		first, err := pc.Peek(1)
		_ = pc.SetReadDeadline(time.Time{})
		if err != nil || len(first) == 0 {
			_ = pc.Close()
			return
		}
		switch first[0] {
		case socks5Ver:
			handleSOCKS5(s.ctx, pc, s.dial, s.onLog, s.auth)
		case socks4Ver:
			handleSOCKS4(s.ctx, pc, s.dial, s.onLog, s.auth)
		default:
			if !s.httpLn.Enqueue(pc) {
				_ = pc.Close()
			}
		}
	}
}

func (s *Server) trackConn(c net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.conns[c] = struct{}{}
	return true
}

func (s *Server) untrackConn(c net.Conn) {
	s.mu.Lock()
	delete(s.conns, c)
	s.mu.Unlock()
}

type trackedConn struct {
	net.Conn
	closeOnce sync.Once
	onClose   func()
}

func (tc *trackedConn) Close() error {
	err := tc.Conn.Close()
	tc.closeOnce.Do(func() {
		if tc.onClose != nil {
			tc.onClose()
		}
	})
	return err
}

func (tc *trackedConn) CloseWrite() error {
	if cw, ok := tc.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

// Close 幂等关闭所有本地监听端口、HTTP 服务与所有活跃代理连接。
func (s *Server) Close() {
	if s == nil {
		return
	}
	s.closeOnce.Do(func() {
		s.cancel()
		CloseListeners(s.listeners)
		_ = s.httpLn.Close()
		_ = s.httpServer.Close()

		s.mu.Lock()
		s.closed = true
		active := make([]net.Conn, 0, len(s.conns))
		for c := range s.conns {
			active = append(active, c)
		}
		s.mu.Unlock()

		for _, c := range active {
			_ = c.Close()
		}
	})
	s.wg.Wait()
}
