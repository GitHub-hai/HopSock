package sshchain

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"hopsock/internal/config"
)

const (
	defaultDialTimeout       = 10 * time.Second
	defaultProbeTimeout      = 8 * time.Second
	defaultKeepAliveInterval = 15 * time.Second
	defaultKeepAliveTimeout  = 10 * time.Second
	defaultKeepAliveMaxMiss  = 3
)

// Options 控制 SSH 链式拨号超时、心跳及事件回调。
type Options struct {
	DialTimeout       time.Duration
	KeepAliveInterval time.Duration
	KeepAliveTimeout  time.Duration
	KeepAliveMaxMiss  int
	HostKeyCallback   ssh.HostKeyCallback
	OnLog             func(level, msg string)
	OnDisconnect      func(hopIndex int, err error)
	OnLatency         func(rttMs int64)
}

func (o Options) withDefaults() Options {
	if o.DialTimeout <= 0 {
		o.DialTimeout = defaultDialTimeout
	}
	if o.KeepAliveInterval <= 0 {
		o.KeepAliveInterval = defaultKeepAliveInterval
	}
	if o.KeepAliveTimeout <= 0 {
		o.KeepAliveTimeout = defaultKeepAliveTimeout
	}
	if o.KeepAliveMaxMiss <= 0 {
		o.KeepAliveMaxMiss = defaultKeepAliveMaxMiss
	}
	return o
}

type hopConn struct {
	index   int
	addr    string
	rawConn net.Conn
	client  *ssh.Client
}

// Chain 维护按顺序建立的多级 SSH 隧道连接，并管理心跳保活与逆序安全释放。
type Chain struct {
	opts      Options
	hops      []hopConn
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	closeOnce sync.Once
	mu        sync.RWMutex
	closed    bool
}

// Connect 按配置顺序逐级建立 SSH 跳板链路。任一跳失败时自动逆序关闭已建立连接。
func Connect(ctx context.Context, hops []config.HopConfig, opts Options) (*Chain, error) {
	if len(hops) == 0 {
		return nil, errors.New("at least 1 SSH hop is required")
	}
	opts = opts.withDefaults()

	logf := func(level, format string, args ...any) {
		if opts.OnLog != nil {
			opts.OnLog(level, fmt.Sprintf(format, args...))
		}
	}

	chainCtx, cancel := context.WithCancel(context.Background())
	established := make([]hopConn, 0, len(hops))

	cleanupEstablished := func() {
		closeHopsReverse(established)
	}

	for i, hop := range hops {
		hopIdx := i + 1
		addr := net.JoinHostPort(strings.TrimSpace(hop.Host), strconv.Itoa(hop.Port))
		logf("info", "Hop #%d dialing %s@%s...", hopIdx, hop.Username, addr)

		authMethods, err := buildAuthMethods(hop)
		if err != nil {
			cleanupEstablished()
			cancel()
			return nil, fmt.Errorf("hop #%d auth config error: %w", hopIdx, err)
		}

		hostKeyCB := opts.HostKeyCallback
		if hostKeyCB == nil {
			hostKeyCB = DefaultTOFUHostKeyCallback(opts.OnLog)
		}
		sshCfg := &ssh.ClientConfig{
			User:            hop.Username,
			Auth:            authMethods,
			HostKeyCallback: hostKeyCB,
			Timeout:         opts.DialTimeout,
		}

		dialCtx, dialCancel := context.WithTimeout(ctx, opts.DialTimeout)
		var rawConn net.Conn
		if i == 0 {
			rawConn, err = (&net.Dialer{Timeout: opts.DialTimeout}).DialContext(dialCtx, "tcp", addr)
		} else {
			prevClient := established[i-1].client
			rawConn, err = dialViaClient(dialCtx, prevClient, "tcp", addr)
		}
		if err != nil {
			dialCancel()
			cleanupEstablished()
			cancel()
			return nil, fmt.Errorf("hop #%d (%s) TCP dial failed: %w", hopIdx, addr, err)
		}

		client, chans, reqs, err := handshakeSSH(dialCtx, rawConn, addr, sshCfg, opts.DialTimeout)
		dialCancel()
		if err != nil {
			_ = rawConn.Close()
			cleanupEstablished()
			cancel()
			var mismatchErr *HostKeyMismatchError
			if errors.As(err, &mismatchErr) {
				mismatchErr.HopIndex = hopIdx
			}
			return nil, fmt.Errorf("hop #%d (%s) SSH handshake/auth failed: %w", hopIdx, addr, err)
		}

		established = append(established, hopConn{
			index:   hopIdx,
			addr:    addr,
			rawConn: rawConn,
			client:  client,
		})

		_ = chans
		_ = reqs
		logf("success", "Hop #%d SSH connected (%s)", hopIdx, addr)
	}

	c := &Chain{
		opts:   opts,
		hops:   established,
		ctx:    chainCtx,
		cancel: cancel,
	}
	c.startKeepAlives()
	return c, nil
}

func handshakeSSH(ctx context.Context, rawConn net.Conn, addr string, cfg *ssh.ClientConfig, timeout time.Duration) (*ssh.Client, <-chan ssh.NewChannel, <-chan *ssh.Request, error) {
	// 注意：ssh.Client.Dial 返回的 tcpChan 不支持 SetDeadline，
	// 因此统一通过 ctx + 独立计时器在超时或取消时主动关闭 rawConn 来中断阻塞握手。
	hsCtx, hsCancel := context.WithTimeout(ctx, timeout)
	defer hsCancel()

	stopWatch := make(chan struct{})
	defer close(stopWatch)

	go func() {
		select {
		case <-hsCtx.Done():
			_ = rawConn.Close()
		case <-stopWatch:
		}
	}()

	conn, chans, reqs, err := ssh.NewClientConn(rawConn, addr, cfg)
	if err != nil {
		if hsCtx.Err() != nil {
			return nil, nil, nil, hsCtx.Err()
		}
		return nil, nil, nil, err
	}

	client := ssh.NewClient(conn, chans, reqs)
	return client, chans, reqs, nil
}

func dialViaClient(ctx context.Context, client *ssh.Client, network, addr string) (net.Conn, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	return client.DialContext(ctx, network, addr)
}

func buildAuthMethods(hop config.HopConfig) ([]ssh.AuthMethod, error) {
	if hop.AuthType == config.AuthKey {
		keyPath, err := expandUserPath(hop.KeyPath)
		if err != nil {
			return nil, err
		}
		keyBytes, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read private key (%s): %w", keyPath, err)
		}

		var signer ssh.Signer
		if hop.Passphrase != "" {
			signer, err = ssh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(hop.Passphrase))
		} else {
			signer, err = ssh.ParsePrivateKey(keyBytes)
			var missing *ssh.PassphraseMissingError
			if errors.As(err, &missing) {
				return nil, errors.New("private key is encrypted; passphrase required")
			}
		}
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	}

	pw := hop.Password
	return []ssh.AuthMethod{
		ssh.Password(pw),
		ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range questions {
				answers[i] = pw
			}
			return answers, nil
		}),
	}, nil
}

func expandUserPath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to resolve home directory: %w", err)
		}
		if p == "~" {
			return home, nil
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}

func (c *Chain) startKeepAlives() {
	lastIdx := len(c.hops) - 1
	for i, h := range c.hops {
		hop := h
		isLast := i == lastIdx
		c.wg.Add(1)
		go c.keepAliveLoop(hop, isLast)
	}
}

func (c *Chain) keepAliveLoop(hop hopConn, isLast bool) {
	defer c.wg.Done()

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- hop.client.Wait()
	}()

	ticker := time.NewTicker(c.opts.KeepAliveInterval)
	defer ticker.Stop()

	misses := 0
	for {
		select {
		case <-c.ctx.Done():
			return
		case err := <-waitCh:
			if c.ctx.Err() != nil {
				return
			}
			if err == nil {
				err = errors.New("remote SSH connection closed")
			}
			c.handleUnexpectedDisconnect(hop.index, err)
			return
		case <-ticker.C:
			rttMs, err := c.sendKeepAlive(c.ctx, hop.client)
			if err != nil {
				if isLast && c.opts.OnLatency != nil {
					c.opts.OnLatency(-1)
				}
				misses++
				if c.opts.OnLog != nil {
					c.opts.OnLog("warn", fmt.Sprintf("Hop #%d keepalive timeout (%d/%d): %v", hop.index, misses, c.opts.KeepAliveMaxMiss, err))
				}
				if misses >= c.opts.KeepAliveMaxMiss {
					c.handleUnexpectedDisconnect(hop.index, fmt.Errorf("keepalive missed %d consecutive times: %w", misses, err))
					return
				}
			} else {
				if misses > 0 && c.opts.OnLog != nil {
					c.opts.OnLog("info", fmt.Sprintf("Hop #%d keepalive recovered (%dms)", hop.index, rttMs))
				}
				misses = 0
				if isLast && c.opts.OnLatency != nil {
					c.opts.OnLatency(rttMs)
				}
			}
		}
	}
}

func (c *Chain) sendKeepAlive(ctx context.Context, client *ssh.Client) (int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	errCh := make(chan error, 1)
	start := time.Now()
	go func() {
		_, _, err := client.SendRequest("keepalive@openssh.com", true, nil)
		errCh <- err
	}()

	timer := time.NewTimer(c.opts.KeepAliveTimeout)
	defer timer.Stop()

	select {
	case <-c.ctx.Done():
		return -1, c.ctx.Err()
	case <-ctx.Done():
		return -1, ctx.Err()
	case err := <-errCh:
		if err != nil {
			return -1, err
		}
		return time.Since(start).Milliseconds(), nil
	case <-timer.C:
		return -1, errors.New("keepalive timeout")
	}
}

// Ping 立即向最后一级 SSH 跳板发送一次 keepalive@openssh.com 请求并测量往返延迟（毫秒）。
func (c *Chain) Ping(ctx context.Context) (int64, error) {
	if c == nil {
		return -1, errors.New("SSH tunnel is not connected")
	}
	c.mu.RLock()
	closed := c.closed
	var last *ssh.Client
	if len(c.hops) > 0 {
		last = c.hops[len(c.hops)-1].client
	}
	c.mu.RUnlock()

	if closed || last == nil {
		return -1, errors.New("SSH tunnel is not connected")
	}
	return c.sendKeepAlive(ctx, last)
}

func (c *Chain) handleUnexpectedDisconnect(hopIndex int, err error) {
	var triggered bool
	c.closeOnce.Do(func() {
		triggered = true
		c.mu.Lock()
		c.closed = true
		c.mu.Unlock()
		c.cancel()
		closeHopsReverse(c.hops)
	})
	if triggered && c.opts.OnDisconnect != nil {
		go c.opts.OnDisconnect(hopIndex, err)
	}
}

// DialContext 通过最后一级 SSH 跳板节点向目标地址发起 TCP 拨号。
func (c *Chain) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	c.mu.RLock()
	closed := c.closed
	var last *ssh.Client
	if len(c.hops) > 0 {
		last = c.hops[len(c.hops)-1].client
	}
	c.mu.RUnlock()

	if closed || last == nil {
		return nil, errors.New("SSH tunnel is not connected")
	}
	return dialViaClient(ctx, last, network, addr)
}

// HopCount 返回当前链路中的跳板总数。
func (c *Chain) HopCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.hops)
}

// Close 主动逆序安全关闭所有 SSH 客户端与底层连接，并等待后台心跳协程退出。
func (c *Chain) Close() {
	if c == nil {
		return
	}
	c.closeOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		c.mu.Unlock()
		c.cancel()
		closeHopsReverse(c.hops)
	})
	c.wg.Wait()
}

func closeHopsReverse(hops []hopConn) {
	for i := len(hops) - 1; i >= 0; i-- {
		if hops[i].client != nil {
			_ = hops[i].client.Close()
		}
		if hops[i].rawConn != nil {
			_ = hops[i].rawConn.Close()
		}
	}
}

// Probe 从第 1 跳开始按顺序链式拨测直至最后一级节点，验证网络可达性与 SSH 认证，返回总耗时（ms），并在结束时逆序关闭全部临时连接。
func Probe(ctx context.Context, hops []config.HopConfig, dialTimeout time.Duration) (int64, error) {
	latencyMs, _, err := ProbeWithLogReason(ctx, hops, dialTimeout)
	return latencyMs, err
}

// ProbeWithLogReason 执行链式拨测，同时返回面向 UI 的错误以及标准英文日志原因（logReason）。
func ProbeWithLogReason(ctx context.Context, hops []config.HopConfig, dialTimeout time.Duration) (int64, string, error) {
	if len(hops) == 0 {
		return -1, "at least 1 SSH hop is required", errors.New("At least 1 SSH hop is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if dialTimeout <= 0 {
		dialTimeout = defaultProbeTimeout
	}

	established := make([]hopConn, 0, len(hops))
	defer func() {
		closeHopsReverse(established)
	}()

	start := time.Now()
	for i, hop := range hops {
		hopIdx := i + 1
		host := strings.TrimSpace(hop.Host)
		if host == "" {
			return -1, "host address is empty", fmt.Errorf("Hop #%d host address is required", hopIdx)
		}
		port := hop.Port
		if port <= 0 || port > 65535 {
			port = 22
		}
		user := strings.TrimSpace(hop.Username)
		if user == "" {
			user = "root"
		}
		hop.Host = host
		hop.Port = port
		hop.Username = user
		addr := net.JoinHostPort(host, strconv.Itoa(port))

		if hop.AuthType == config.AuthKey && strings.TrimSpace(hop.KeyPath) == "" {
			return -1, "private key path is required", fmt.Errorf("Hop #%d (%s): private key path is required", hopIdx, addr)
		}
		authMethods, err := buildAuthMethods(hop)
		if err != nil {
			uiErr, logReason := formatProbeErrors(hopIdx, addr, "auth_cfg", err)
			return -1, logReason, uiErr
		}

		sshCfg := &ssh.ClientConfig{
			User:            user,
			Auth:            authMethods,
			HostKeyCallback: DefaultTOFUHostKeyCallback(nil),
			Timeout:         dialTimeout,
		}

		dialCtx, dialCancel := context.WithTimeout(ctx, dialTimeout)
		var rawConn net.Conn
		if i == 0 {
			rawConn, err = (&net.Dialer{Timeout: dialTimeout}).DialContext(dialCtx, "tcp", addr)
		} else {
			rawConn, err = dialViaClient(dialCtx, established[i-1].client, "tcp", addr)
		}
		if err != nil {
			dialCancel()
			uiErr, logReason := formatProbeErrors(hopIdx, addr, "tcp", err)
			return -1, logReason, uiErr
		}

		client, _, _, err := handshakeSSH(dialCtx, rawConn, addr, sshCfg, dialTimeout)
		dialCancel()
		if err != nil {
			_ = rawConn.Close()
			var mismatchErr *HostKeyMismatchError
			if errors.As(err, &mismatchErr) {
				mismatchErr.HopIndex = hopIdx
			}
			uiErr, logReason := formatProbeErrors(hopIdx, addr, "ssh", err)
			return -1, logReason, uiErr
		}

		established = append(established, hopConn{
			index:   hopIdx,
			addr:    addr,
			rawConn: rawConn,
			client:  client,
		})
	}

	return time.Since(start).Milliseconds(), "", nil
}

type probeWrappedError struct {
	msg string
	err error
}

func (e *probeWrappedError) Error() string { return e.msg }
func (e *probeWrappedError) Unwrap() error { return e.err }

func formatProbeErrors(hopIdx int, addr, stage string, err error) (error, string) {
	if err == nil {
		return fmt.Errorf("Hop #%d (%s) connection failed", hopIdx, addr), "connection failed"
	}
	if stage == "auth_cfg" {
		return fmt.Errorf("Hop #%d (%s) private key error: %v", hopIdx, addr, err), fmt.Sprintf("private key config error: %v", err)
	}

	var netErr net.Error
	lower := strings.ToLower(err.Error())
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) || strings.Contains(lower, "i/o timeout") || strings.Contains(lower, "timed out") {
		return fmt.Errorf("Hop #%d (%s) connection timed out", hopIdx, addr), "connection timed out"
	}

	if stage == "ssh" {
		var mismatchErr *HostKeyMismatchError
		if errors.As(err, &mismatchErr) {
			return &probeWrappedError{
				msg: fmt.Sprintf("Hop #%d (%s) host key mismatch (possible MITM)", hopIdx, addr),
				err: mismatchErr,
			}, "ssh host key mismatch (possible MITM)"
		}
		if strings.Contains(lower, "unable to authenticate") || strings.Contains(lower, "permission denied") || strings.Contains(lower, "no supported methods remain") {
			return fmt.Errorf("Hop #%d (%s) authentication failed", hopIdx, addr), "ssh authentication failed"
		}
		return fmt.Errorf("Hop #%d (%s) SSH handshake failed: %v", hopIdx, addr, err), fmt.Sprintf("ssh handshake failed: %v", err)
	}

	if strings.Contains(lower, "connection refused") || strings.Contains(lower, "actively refused") {
		return fmt.Errorf("Hop #%d (%s) connection refused", hopIdx, addr), "connection refused"
	}
	if strings.Contains(lower, "no such host") || strings.Contains(lower, "lookup") {
		return fmt.Errorf("Hop #%d (%s) host lookup failed", hopIdx, addr), "host lookup failed"
	}
	if strings.Contains(lower, "network is unreachable") || strings.Contains(lower, "no route to host") {
		return fmt.Errorf("Hop #%d (%s) network unreachable", hopIdx, addr), "network unreachable"
	}
	return fmt.Errorf("Hop #%d (%s) connection failed: %v", hopIdx, addr, err), fmt.Sprintf("connection failed: %v", err)
}
