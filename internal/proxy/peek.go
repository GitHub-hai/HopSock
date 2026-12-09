package proxy

import (
	"bufio"
	"io"
	"net"
	"sync"
)

type peekConn struct {
	net.Conn
	r *bufio.Reader
}

func newPeekConn(c net.Conn) *peekConn {
	return &peekConn{
		Conn: c,
		r:    bufio.NewReaderSize(c, 4096),
	}
}

func (p *peekConn) Peek(n int) ([]byte, error) {
	return p.r.Peek(n)
}

func (p *peekConn) Read(b []byte) (int, error) {
	return p.r.Read(b)
}

func (p *peekConn) CloseWrite() error {
	if cw, ok := p.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

func closeWrite(c net.Conn) {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		_ = cw.CloseWrite()
	}
}

// relay 在两个连接之间全双工转发数据，任一方向结束时安全半关/关闭对端并等待两侧完成。
func relay(a, b net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	copySide := func(dst, src net.Conn) {
		defer wg.Done()
		_, _ = io.Copy(dst, src)
		closeWrite(dst)
	}

	go copySide(a, b)
	go copySide(b, a)
	wg.Wait()
	_ = a.Close()
	_ = b.Close()
}
