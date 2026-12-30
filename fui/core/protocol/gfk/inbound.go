// Package gfk runs the GFW-Knocker raw-TCP (TCP-violation) tunnel server inside
// AnodE Panel's sing-box core.
//
// Upstream: https://github.com/GFW-knocker/gfw_resist_tcp_proxy (go implementation, GPL-3.0),
// vendored under ./upstream by scripts/assemble.sh. On Linux it is 100% CGo-free
// (AF_INET/SOCK_RAW + AF_PACKET/SOCK_DGRAM) and automatically manages iptables
// NOTRACK and kernel-RST suppression rules for its carrier port range.
package gfk

import (
	"context"
	"io"
	"log/slog"
	"net"
	"sync"
	"time"

	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/carrier"
	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/config"
	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/firewall"
	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/transport"
	"github.com/alireza0/s-ui/core/protocol/gfk/upstream/tunnel"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

const TypeGFK = "gfk"

// InboundOptions configures a GFW-Resist Raw-TCP (gfk) server inbound.
type InboundOptions struct {
	option.ListenOptions
	Key            string   `json:"key,omitempty"`
	Transport      string   `json:"transport,omitempty"`        // "kcp" (default) or "quic"
	ServerPortSpan int      `json:"server_port_span,omitempty"` // default 8 (1..64)
	MTU            int      `json:"mtu,omitempty"`              // default 1400
	SeqMode        string   `json:"seq_mode,omitempty"`         // "random" (default), "fixed", or "realistic"
	TCPFlags       []string `json:"tcp_flags,omitempty"`        // default ["ack", "psh"]
	Interface      string   `json:"interface,omitempty"`        // empty = auto-detect
	VPSIP          string   `json:"vps_ip,omitempty"`           // empty = auto-derive per client
	AllowSocks5    *bool    `json:"allow_socks5,omitempty"`     // default true
	BackendIP      string   `json:"backend_ip,omitempty"`       // default "127.0.0.1"
	AllowedPorts   []int    `json:"allowed_ports,omitempty"`    // empty = all (except port 25)
	ManageFirewall *bool    `json:"manage_firewall,omitempty"`  // default true
	// Optional KCP tunables (0 = gfk defaults)
	KCPNoDelay   *int `json:"kcp_nodelay,omitempty"`
	KCPInterval  int  `json:"kcp_interval,omitempty"`
	KCPResend    *int `json:"kcp_resend,omitempty"`
	KCPNC        *int `json:"kcp_nc,omitempty"`
	KCPSndWnd    int  `json:"kcp_sndwnd,omitempty"`
	KCPRcvWnd    int  `json:"kcp_rcvwnd,omitempty"`
	KCPFECData   int  `json:"kcp_fec_data,omitempty"`
	KCPFECParity int  `json:"kcp_fec_parity,omitempty"`
}

func RegisterInbound(registry *inbound.Registry) {
	inbound.Register[InboundOptions](registry, TypeGFK, NewInbound)
}

func (o *InboundOptions) normalized() (config.Config, bool, error) {
	if o.Key == "" {
		return config.Config{}, false, E.New("gfk: key is required")
	}
	port := o.ListenPort
	if port == 0 {
		port = 45000
	}
	span := o.ServerPortSpan
	if span <= 0 {
		span = 8
	}
	if span > 64 {
		return config.Config{}, false, E.New("gfk: server_port_span must be 1..64")
	}
	if int(port)+span-1 > 65535 {
		return config.Config{}, false, E.New("gfk: listen_port + server_port_span exceeds 65535")
	}

	cfg := config.Default()
	cfg.Mode = config.ModeServer
	switch o.Transport {
	case "", "kcp":
		cfg.Transport = config.TransportKCP
	case "quic":
		cfg.Transport = config.TransportQUIC
	default:
		return config.Config{}, false, E.New("gfk: unsupported transport ", o.Transport)
	}
	cfg.Carrier.ServerPort = port
	cfg.Carrier.ServerPortSpan = span
	cfg.Carrier.Interface = o.Interface
	cfg.Carrier.VPSIP = o.VPSIP
	if o.MTU > 0 {
		cfg.Carrier.MTU = o.MTU
	}
	if len(o.TCPFlags) > 0 {
		cfg.Carrier.TCPFlags = o.TCPFlags
	}
	if o.SeqMode != "" {
		cfg.Carrier.SeqMode = o.SeqMode
	} else {
		cfg.Carrier.SeqMode = string(carrier.SeqRandom)
	}
	cfg.Auth.Key = o.Key

	if o.KCPNoDelay != nil {
		cfg.KCP.NoDelay = *o.KCPNoDelay
	}
	if o.KCPInterval > 0 {
		cfg.KCP.Interval = o.KCPInterval
	}
	if o.KCPResend != nil {
		cfg.KCP.Resend = *o.KCPResend
	}
	if o.KCPNC != nil {
		cfg.KCP.NC = *o.KCPNC
	}
	if o.KCPSndWnd > 0 {
		cfg.KCP.SndWnd = o.KCPSndWnd
	}
	if o.KCPRcvWnd > 0 {
		cfg.KCP.RcvWnd = o.KCPRcvWnd
	}
	if o.KCPFECData > 0 && o.KCPFECParity > 0 {
		cfg.KCP.FECData = o.KCPFECData
		cfg.KCP.FECParity = o.KCPFECParity
	}

	allowSocks5 := true
	if o.AllowSocks5 != nil {
		allowSocks5 = *o.AllowSocks5
	}
	cfg.Server.AllowSocks5 = allowSocks5
	if o.BackendIP != "" {
		cfg.Server.BackendIP = o.BackendIP
	} else {
		cfg.Server.BackendIP = "127.0.0.1"
	}
	cfg.Server.AllowedPorts = o.AllowedPorts

	manageFW := true
	if o.ManageFirewall != nil {
		manageFW = *o.ManageFirewall
	}
	if manageFW {
		cfg.Firewall.Manage = config.FirewallYes
	} else {
		cfg.Firewall.Manage = config.FirewallNo
	}

	if err := cfg.Validate(); err != nil {
		return config.Config{}, false, E.Cause(err, "gfk config")
	}
	return cfg, manageFW, nil
}

type Inbound struct {
	inbound.Adapter
	ctx      context.Context
	logger   log.ContextLogger
	router   adapter.ConnectionRouterEx
	detour   string
	cfg      config.Config
	manageFW bool

	mu       sync.Mutex
	cancel   context.CancelFunc
	car      *carrier.Carrier
	lis      transport.Listener
	removeFW func() error
}

func NewInbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options InboundOptions) (adapter.Inbound, error) {
	cfg, manageFW, err := options.normalized()
	if err != nil {
		return nil, err
	}
	return &Inbound{
		Adapter:  inbound.NewAdapter(TypeGFK, tag),
		ctx:      ctx,
		logger:   logger,
		router:   router,
		detour:   options.Detour,
		cfg:      cfg,
		manageFW: manageFW,
	}, nil
}

func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	scope.Add(h.Close)

	var vpsIP net.IP
	if h.cfg.Carrier.VPSIP != "" {
		vpsIP = net.ParseIP(h.cfg.Carrier.VPSIP)
		if vpsIP == nil {
			return E.New("gfk: invalid vps_ip ", h.cfg.Carrier.VPSIP)
		}
	}

	var removeFW func() error
	if h.manageFW {
		fwRules := firewall.Rules{
			PortStart: h.cfg.Carrier.ServerPort,
			PortEnd:   h.cfg.Carrier.ServerPort + uint16(h.cfg.Carrier.ServerPortSpan) - 1,
		}
		var err error
		removeFW, err = firewall.Install(fwRules)
		if err != nil {
			return E.Cause(err, "gfk: install iptables RST-suppression rules")
		}
	}

	car, err := carrier.Open(carrier.Options{
		Role:           carrier.RoleServer,
		VPSIP:          vpsIP,
		ServerPort:     h.cfg.Carrier.ServerPort,
		ServerPortSpan: h.cfg.Carrier.ServerPortSpan,
		Interface:      h.cfg.Carrier.Interface,
		TCPFlags:       h.cfg.Carrier.TCPFlags,
		SeqMode:        h.cfg.Carrier.SeqMode,
		Warn: func(msg string, args ...any) {
			h.logger.Warn("gfk[", h.Tag(), "]: ", msg)
		},
	})
	if err != nil {
		if removeFW != nil {
			_ = removeFW()
		}
		return E.Cause(err, "gfk: open raw-TCP carrier")
	}

	kcpCfg, _ := h.cfg.EffectiveKCP()
	lis, err := transport.Listen(car, transport.Params{
		Transport:        h.cfg.Transport,
		Key:              h.cfg.Auth.Key,
		MTU:              h.cfg.TransportMTU(),
		KeepAliveSeconds: h.cfg.Client.KeepAliveSeconds,
		KCP:              kcpCfg,
		QUIC:             h.cfg.QUIC,
	})
	if err != nil {
		_ = car.Close()
		if removeFW != nil {
			_ = removeFW()
		}
		return E.Cause(err, "gfk: start ", h.cfg.Transport, " listener")
	}

	runCtx, cancel := context.WithCancel(h.ctx)
	h.mu.Lock()
	h.cancel = cancel
	h.car = car
	h.lis = lis
	h.removeFW = removeFW
	h.mu.Unlock()

	srv := tunnel.NewServer(h.cfg.Server, h.cfg.Auth.Key, slog.New(slog.DiscardHandler))
	go func() {
		if err := srv.ServeWithRouter(runCtx, lis, h.routeTCP); err != nil && runCtx.Err() == nil {
			h.logger.Error("gfk[", h.Tag(), "] stopped: ", err)
		}
	}()
	h.logger.Info("gfk inbound ", h.Tag(), " listening on TCP ", h.cfg.Carrier.ServerPort, "-", int(h.cfg.Carrier.ServerPort)+h.cfg.Carrier.ServerPortSpan-1, " (", h.cfg.Transport, ", seq=", h.cfg.Carrier.SeqMode, ")")
	return nil
}

func (h *Inbound) routeTCP(ctx context.Context, st transport.Stream, source net.Addr, target string) {
	dest := M.ParseSocksaddr(target)
	if !dest.IsValid() {
		_ = st.Close()
		return
	}
	src := M.SocksaddrFromNet(source)
	rctx := log.ContextWithNewID(ctx)
	metadata := adapter.InboundContext{
		Inbound:     h.Tag(),
		InboundType: h.Type(),
		//nolint:staticcheck
		InboundDetour: h.detour,
		Source:        src,
		Destination:   dest,
	}
	conn := &streamConn{ReadWriteCloser: st, remote: source}
	h.router.RouteConnectionEx(rctx, conn, metadata, N.OnceClose(func(error) {
		_ = st.Close()
	}))
}

func (h *Inbound) Close() error {
	h.mu.Lock()
	cancel := h.cancel
	lis := h.lis
	car := h.car
	removeFW := h.removeFW
	h.cancel, h.lis, h.car, h.removeFW = nil, nil, nil, nil
	h.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if lis != nil {
		_ = lis.Close()
	}
	if car != nil {
		_ = car.Close()
	}
	if removeFW != nil {
		_ = removeFW()
	}
	return nil
}

// streamConn adapts transport.Stream (io.ReadWriteCloser) to net.Conn for sing-box routing.
type streamConn struct {
	io.ReadWriteCloser
	remote net.Addr
}

func (c *streamConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
}

func (c *streamConn) RemoteAddr() net.Addr {
	if c.remote != nil {
		return c.remote
	}
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
}

func (c *streamConn) SetDeadline(t time.Time) error {
	if d, ok := c.ReadWriteCloser.(interface{ SetDeadline(time.Time) error }); ok {
		return d.SetDeadline(t)
	}
	return nil
}

func (c *streamConn) SetReadDeadline(t time.Time) error {
	if d, ok := c.ReadWriteCloser.(interface{ SetReadDeadline(time.Time) error }); ok {
		return d.SetReadDeadline(t)
	}
	return nil
}

func (c *streamConn) SetWriteDeadline(t time.Time) error {
	if d, ok := c.ReadWriteCloser.(interface{ SetWriteDeadline(time.Time) error }); ok {
		return d.SetWriteDeadline(t)
	}
	return nil
}
