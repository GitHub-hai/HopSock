package proxy

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

var hopByHopHeaders = []string{
	"Connection",
	"Keep-Alive",
	"Proxy-Authenticate",
	"Proxy-Authorization",
	"Proxy-Connection",
	"TE",
	"Trailers",
	"Transfer-Encoding",
	"Upgrade",
}

// chanListener 将 Mixed 分流后的 HTTP 连接投入内存 channel 交给 http.Server 处理。
type chanListener struct {
	addr   net.Addr
	ch     chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func newChanListener(addr net.Addr) *chanListener {
	return &chanListener{
		addr:   addr,
		ch:     make(chan net.Conn, 128),
		closed: make(chan struct{}),
	}
}

func (l *chanListener) Enqueue(c net.Conn) bool {
	select {
	case <-l.closed:
		return false
	default:
	}
	select {
	case <-l.closed:
		return false
	case l.ch <- c:
		return true
	default:
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-l.closed:
		return false
	case l.ch <- c:
		return true
	case <-timer.C:
		return false
	}
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c, ok := <-l.ch:
		if !ok {
			return nil, net.ErrClosed
		}
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *chanListener) Close() error {
	l.once.Do(func() {
		close(l.closed)
	})
	return nil
}

func (l *chanListener) Addr() net.Addr {
	return l.addr
}

func newHTTPHandler(baseCtx context.Context, dial DialFunc, onLog LogFunc, auth ProxyAuth) (http.Handler, *http.Transport) {
	transport := &http.Transport{
		DialContext:           dial,
		ForceAttemptHTTP2:     false,
		DisableCompression:    true,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.Enabled() && !checkHTTPProxyAuth(r.Header.Get("Proxy-Authorization"), auth) {
			w.Header().Set("Proxy-Authenticate", `Basic realm="HopSock"`)
			http.Error(w, "Proxy Authentication Required", http.StatusProxyAuthRequired)
			return
		}
		if r.Method == http.MethodConnect {
			handleHTTPConnect(baseCtx, w, r, dial, onLog)
			return
		}
		handleHTTPForward(w, r, transport, onLog)
	})
	return handler, transport
}

func checkHTTPProxyAuth(headerVal string, auth ProxyAuth) bool {
	const prefix = "Basic "
	if len(headerVal) < len(prefix) || !strings.EqualFold(headerVal[:len(prefix)], prefix) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(headerVal[len(prefix):]))
	if err != nil {
		return false
	}
	user, pass, ok := strings.Cut(string(raw), ":")
	if !ok {
		return false
	}
	return auth.Match(user, pass)
}

func handleHTTPConnect(baseCtx context.Context, w http.ResponseWriter, r *http.Request, dial DialFunc, onLog LogFunc) {
	target := r.Host
	if !strings.Contains(target, ":") {
		target += ":443"
	}

	dialCtx, cancel := context.WithTimeout(baseCtx, 15*time.Second)
	remote, err := dial(dialCtx, "tcp", target)
	cancel()
	if err != nil {
		if onLog != nil {
			onLog("warn", "HTTP CONNECT dial failed ("+target+"): "+err.Error())
		}
		http.Error(w, "Bad Gateway: "+err.Error(), http.StatusBadGateway)
		return
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		_ = remote.Close()
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	clientConn, bufRW, err := hijacker.Hijack()
	if err != nil {
		_ = remote.Close()
		return
	}

	if _, err := io.WriteString(clientConn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		_ = clientConn.Close()
		_ = remote.Close()
		return
	}

	// 将 Hijack 前可能已读入 bufio.Reader 的剩余字节包装出来一并转发
	wrapped := &bufferedHijackConn{Conn: clientConn, br: bufRW.Reader}
	relay(wrapped, remote)
}

func handleHTTPForward(w http.ResponseWriter, r *http.Request, transport *http.Transport, onLog LogFunc) {
	if r.URL == nil || !r.URL.IsAbs() || r.URL.Host == "" {
		http.Error(w, "Bad Request: absolute URI required for HTTP proxy", http.StatusBadRequest)
		return
	}
	outReq := r.Clone(r.Context())
	outReq.RequestURI = ""
	removeHopByHopHeaders(outReq.Header)

	resp, err := transport.RoundTrip(outReq)
	if err != nil {
		if !errors.Is(err, context.Canceled) && onLog != nil {
			onLog("warn", "HTTP forward failed ("+r.Host+"): "+err.Error())
		}
		http.Error(w, "Bad Gateway: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	removeHopByHopHeaders(resp.Header)
	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func removeHopByHopHeaders(h http.Header) {
	for _, key := range hopByHopHeaders {
		h.Del(key)
	}
}

type bufferedHijackConn struct {
	net.Conn
	br *bufio.Reader
}

func (b *bufferedHijackConn) Read(p []byte) (int, error) {
	if b.br != nil {
		if b.br.Buffered() > 0 {
			return b.br.Read(p)
		}
		b.br = nil
	}
	return b.Conn.Read(p)
}

func (b *bufferedHijackConn) CloseWrite() error {
	if cw, ok := b.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}
