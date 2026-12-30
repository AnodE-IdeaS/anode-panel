package server

import (
	"context"
	"fmt"
	"net"

	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/datagram"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/pkg/buffer"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/pkg/seal"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/protocol"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/socket"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/tnet"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/tnet/kcp"
)

// TCPRouteFunc handles an accepted Paqet TCP stream (e.g. routing through sing-box).
type TCPRouteFunc func(ctx context.Context, strm tnet.Strm, target string)

// StartWithRouter starts the Paqet server and dispatches non-loopback PTCP streams
// through onTCP (when non-nil), while loopback targets (127.0.0.1 / ::1) still dial
// directly so Iran-server port forwards reach local AnodE Panel inbounds for per-user accounting.
func (s *Server) StartWithRouter(ctx context.Context, forwardOnly bool, onTCP TCPRouteFunc) error {
	sealer, err := seal.New(s.cfg.Transport.Key, s.cfg.Role)
	if err != nil {
		return fmt.Errorf("could not set up encryption: %w", err)
	}
	packetConn, err := socket.New(&s.cfg.Network, s.cfg.Transport.KCP.MTU, sealer)
	if err != nil {
		return fmt.Errorf("could not open packet connection: %w", err)
	}
	listener, err := kcp.Listen(s.cfg.Transport.KCP, packetConn)
	if err != nil {
		return fmt.Errorf("could not start KCP listener: %w", err)
	}
	s.packetConn, s.listener = packetConn, listener

	go s.readLoop(ctx)
	go s.listenWithRouter(ctx, listener, forwardOnly, onTCP)
	context.AfterFunc(ctx, func() { _ = listener.Close() })
	return nil
}

func (s *Server) listenWithRouter(ctx context.Context, listener tnet.Listener, forwardOnly bool, onTCP TCPRouteFunc) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}
		go func() {
			defer conn.Close()
			defer s.listener.DeleteClientTCPF(conn.RemoteAddr())
			for {
				strm, err := conn.AcceptStrm()
				if err != nil {
					return
				}
				go s.handleStrmWithRouter(ctx, strm, forwardOnly, onTCP)
			}
		}()
	}
}

func (s *Server) handleStrmWithRouter(ctx context.Context, strm tnet.Strm, forwardOnly bool, onTCP TCPRouteFunc) {
	var p protocol.Proto
	if err := p.Read(strm); err != nil {
		_ = strm.Close()
		return
	}

	switch p.Type {
	case protocol.PTCPF:
		defer strm.Close()
		s.handleTCPF(strm, &p)
	case protocol.PTCP:
		target := p.Addr.String()
		host, portStr, _ := net.SplitHostPort(target)
		if portStr == "25" {
			_ = strm.Close()
			return
		}
		ip := net.ParseIP(host)
		isLoopback := (ip != nil && ip.IsLoopback()) || host == "localhost"
		if forwardOnly && !isLoopback {
			_ = strm.Close()
			return
		}
		if !isLoopback && onTCP != nil {
			onTCP(ctx, strm, target)
			return
		}
		defer strm.Close()
		s.handleTCP(ctx, strm, target)
	case protocol.PUDP:
		defer strm.Close()
		target := p.Addr.String()
		host, _, _ := net.SplitHostPort(target)
		ip := net.ParseIP(host)
		isLoopback := (ip != nil && ip.IsLoopback()) || host == "localhost"
		if forwardOnly && !isLoopback {
			return
		}
		s.handleUDPProtocol(ctx, strm, &p)
	default:
		_ = strm.Close()
	}
}

// Keep unused imports referenced if upstream datagram/buffer evolve.
var (
	_ = datagram.Decode
	_ = buffer.UDPSize
)
