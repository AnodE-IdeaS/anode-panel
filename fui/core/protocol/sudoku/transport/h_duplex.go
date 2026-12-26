package sudoku

import (
	"net"

	N "github.com/sagernet/sing/common/network"
)

// duplexConn gives a connection sing-box wrapped (a tracked one has no CloseWrite of its own) the
// CloseWrite the layers above look for. Without it the end of a connection was dropped in silence, and
// both ends stayed open until the other side closed.
type duplexConn struct {
	net.Conn
}

// NewDuplexConn makes the end of conn's write side reach the peer.
func NewDuplexConn(conn net.Conn) net.Conn {
	if _, isWriteCloser := conn.(N.WriteCloser); isWriteCloser {
		return conn
	}
	return &duplexConn{conn}
}

func (c *duplexConn) CloseWrite() error {
	if writeCloser, isWriteCloser := unwrapWriteCloser(c.Conn); isWriteCloser {
		return writeCloser.CloseWrite()
	}
	return c.Conn.Close() // it cannot be half closed: end it, as sing-box does with any such connection
}

// unwrapWriteCloser walks replaceable write wrappers to find an underlying
// N.WriteCloser (matches hiddify/sing's N.UnwrapWriteCloser without requiring
// Hiddify's fork of github.com/sagernet/sing).
func unwrapWriteCloser(conn any) (N.WriteCloser, bool) {
	for conn != nil {
		if wc, ok := conn.(N.WriteCloser); ok {
			return wc, true
		}
		if r, ok := conn.(interface{ WriterReplaceable() bool }); !ok || !r.WriterReplaceable() {
			return nil, false
		}
		u, ok := conn.(interface{ Upstream() any })
		if !ok {
			return nil, false
		}
		conn = u.Upstream()
	}
	return nil, false
}
