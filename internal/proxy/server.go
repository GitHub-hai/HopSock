package proxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"hopsock/internal/config"
)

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
		return nil, fmt.Errorf("本地监听 %s 失败: %w", addr, err)
	}
	return StartWithListeners([]net.Listener{ln}, proto, dial, onLog)
}

// StartWithListeners 基于已成功绑定的多组 net.Listener 启动本地多协议代理服务。
func StartWithListeners(listeners []net.Listener, proto config.ProtocolType, dial DialFunc, onLog LogFunc) (*Server, error) {
	if len(listeners) == 0 {
		return nil, errors.New("at least 1 local listener is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	httpLn := newChanListener(listeners[0].Addr())
	httpSrv := &http.Server{
		Handler:           newHTTPHandler(ctx, dial, onLog),
		ReadHeaderTimeout: 15 * time.Second,
	}

	s := &Server{
		listeners:  listeners,
		httpLn:     httpLn,
		httpServer: httpSrv,
		proto:      proto,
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
		if !s.trackConn(conn) {
			_ = conn.Close()
			return
		}

		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			defer s.untrackConn(c)
			s.dispatch(c)
		}(conn)
	}
}

func (s *Server) dispatch(raw net.Conn) {
	pc := newPeekConn(raw)

	switch s.proto {
	case config.ProtoSOCKS5:
		handleSOCKS5(s.ctx, pc, s.dial, s.onLog)
	case config.ProtoSOCKS4:
		handleSOCKS4(s.ctx, pc, s.dial, s.onLog)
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
			handleSOCKS5(s.ctx, pc, s.dial, s.onLog)
		case socks4Ver:
			handleSOCKS4(s.ctx, pc, s.dial, s.onLog)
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
		for c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
	})
	s.wg.Wait()
}
