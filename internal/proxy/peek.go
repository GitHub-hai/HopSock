package proxy

import (
	"bufio"
	"io"
	"net"
	"sync"
	"time"
)

const (
	relayBufSize                   = 32 * 1024
	relayHalfCloseFallbackTimeout  = 5 * time.Second
)

var (
	peekReaderPool = sync.Pool{
		New: func() any {
			return bufio.NewReaderSize(nil, 4096)
		},
	}
	relayBufPool = sync.Pool{
		New: func() any {
			buf := make([]byte, relayBufSize)
			return &buf
		},
	}
)

type peekConn struct {
	net.Conn
	r *bufio.Reader
}

func newPeekConn(c net.Conn) *peekConn {
	br := peekReaderPool.Get().(*bufio.Reader)
	br.Reset(c)
	return &peekConn{
		Conn: c,
		r:    br,
	}
}

func (p *peekConn) Peek(n int) ([]byte, error) {
	return p.r.Peek(n)
}

func (p *peekConn) releaseReader() {
	if p.r != nil {
		p.r.Reset(nil)
		peekReaderPool.Put(p.r)
		p.r = nil
	}
}

func (p *peekConn) Read(b []byte) (int, error) {
	if p.r != nil {
		if p.r.Buffered() > 0 {
			return p.r.Read(b)
		}
		p.releaseReader()
	}
	return p.Conn.Read(b)
}

func (p *peekConn) CloseWrite() error {
	if cw, ok := p.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

func closeWrite(c net.Conn) bool {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
		return true
	}
	return false
}

// relay 在两个连接之间全双工转发数据，使用 buffer 池减少分配；
// 若一侧异常报错则立即关闭双端，若正常 EOF 且目标不支持 CloseWrite 则启用短超时兜底。
func relay(a, b net.Conn) {
	relayWithFallbackTimeout(a, b, relayHalfCloseFallbackTimeout)
}

func relayWithFallbackTimeout(a, b net.Conn, fallbackTimeout time.Duration) {
	type relayResult struct {
		err        error
		halfClosed bool
	}

	done := make(chan relayResult, 2)

	copySide := func(dst, src net.Conn) {
		bufPtr := relayBufPool.Get().(*[]byte)
		defer relayBufPool.Put(bufPtr)
		_, err := io.CopyBuffer(dst, src, *bufPtr)
		halfClosed := false
		if err == nil {
			halfClosed = closeWrite(dst)
		}
		done <- relayResult{err: err, halfClosed: halfClosed}
	}

	go copySide(a, b)
	go copySide(b, a)

	first := <-done
	if first.err != nil {
		_ = a.Close()
		_ = b.Close()
		<-done
		return
	}

	if first.halfClosed {
		<-done
		_ = a.Close()
		_ = b.Close()
		return
	}

	timer := time.NewTimer(fallbackTimeout)
	select {
	case <-done:
		timer.Stop()
	case <-timer.C:
		_ = a.Close()
		_ = b.Close()
		<-done
	}
	_ = a.Close()
	_ = b.Close()
}
