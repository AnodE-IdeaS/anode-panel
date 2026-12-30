package tunnel

import (
	"context"
	"errors"
	"net"
	"sync/atomic"

	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/transport"
)

// TCPRouteFunc routes an accepted non-backend TCP stream (e.g. through sing-box).
// When nil, Server falls back to direct net.DialTimeout.
type TCPRouteFunc func(ctx context.Context, st transport.Stream, source net.Addr, target string)

// ServeWithRouter accepts sessions from lis and dispatches SOCKS5 TCP targets
// through onTCP (when non-nil), while backend port-forward targets (atypBackendPort)
// still dial cfg.BackendIP directly so local AnodE Panel inbounds handle per-user auth.
func (s *Server) ServeWithRouter(ctx context.Context, lis transport.Listener, onTCP TCPRouteFunc) error {
	go func() { <-ctx.Done(); lis.Close() }()
	for {
		sess, err := lis.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return nil
			default:
				return err
			}
		}
		go s.handleSessionWithRouter(ctx, sess, onTCP)
	}
}

func (s *Server) handleSessionWithRouter(ctx context.Context, sess transport.Session, onTCP TCPRouteFunc) {
	peer := sess.RemoteAddr()
	var verified atomic.Bool
	defer func() {
		_ = sess.Close()
	}()
	for {
		st, err := sess.AcceptStream()
		if err != nil {
			return
		}
		go s.handleStreamWithRouter(ctx, st, peer, &verified, onTCP)
	}
}

func (s *Server) handleStreamWithRouter(ctx context.Context, st transport.Stream, peer net.Addr, verified *atomic.Bool, onTCP TCPRouteFunc) {
	req, err := readConnectReq(st, s.psk)
	if err != nil {
		if errors.Is(err, errAuth) {
			_ = writeStatus(st, statusAuthFail)
		} else {
			_ = writeStatus(st, statusBadReq)
		}
		_ = st.Close()
		return
	}

	if req.Cmd == cmdHello {
		verified.CompareAndSwap(false, true)
		_ = writeStatus(st, statusOK)
		_ = st.Close()
		return
	}

	target, ok := s.resolveTarget(req)
	if !ok {
		_ = writeStatus(st, statusBadReq)
		_ = st.Close()
		return
	}

	// Block SMTP port 25 by default unless the operator explicitly allowlisted it.
	if req.Port == 25 && len(s.cfg.AllowedPorts) == 0 {
		_ = writeStatus(st, statusBadReq)
		_ = st.Close()
		return
	}

	switch req.Cmd {
	case cmdConnectTCP:
		if req.Atyp != atypBackendPort && onTCP != nil {
			if err := writeStatus(st, statusOK); err != nil {
				_ = st.Close()
				return
			}
			onTCP(ctx, st, peer, target)
			return
		}
		defer st.Close()
		s.handleTCP(st, target)
	case cmdConnectUDP:
		defer st.Close()
		s.handleUDP(st, target)
	default:
		_ = writeStatus(st, statusBadReq)
		_ = st.Close()
	}
}
