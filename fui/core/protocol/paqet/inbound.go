// Package paqet runs a Paqet raw-TCP KCP server inside AnodE Panel's sing-box core.
//
// Upstream: https://github.com/hanselime/paqet (MIT), vendored under ./upstream by
// scripts/assemble.sh with a pure-Go Linux AF_PACKET socket backend (zero libpcap CGo)
// and automatic iptables NOTRACK + RST-suppression via gfk's firewall helper.
package paqet

import (
	"context"
	"sync"

	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/conf"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/server"
	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/tnet"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

const TypePaqet = "paqet"

// InboundOptions configures a Paqet raw-TCP KCP server inbound.
type InboundOptions struct {
	option.ListenOptions
	Key            string   `json:"key,omitempty"`
	KCPMode        string   `json:"kcp_mode,omitempty"`        // "fast" (default), "normal", "fast2", "fast3"
	MTU            int      `json:"mtu,omitempty"`             // default 1350
	Conn           int      `json:"conn,omitempty"`            // default 1 (client hint & KCP conn setting)
	LocalFlags     []string `json:"local_flags,omitempty"`     // default ["PA"]
	RemoteFlags    []string `json:"remote_flags,omitempty"`    // default ["PA"]
	Interface      string   `json:"interface,omitempty"`       // empty = auto-detect
	LocalIP        string   `json:"local_ip,omitempty"`        // empty = auto-detect
	RouterMAC      string   `json:"router_mac,omitempty"`      // empty = auto-detect default gateway MAC
	ManageFirewall *bool    `json:"manage_firewall,omitempty"` // default true
	ForwardOnly    bool     `json:"forward_only,omitempty"`    // true = allow only 127.0.0.1 local inbound forwarding
	// Client subscription entry (not used by server): Iran-relay or local Paqet SOCKS5 address (e.g. 127.0.0.1:1080)
	ClientAddr string `json:"client_addr,omitempty"`
	ClientUser string `json:"client_user,omitempty"`
	ClientPass string `json:"client_pass,omitempty"`
}

func RegisterInbound(registry *inbound.Registry) {
	inbound.Register[InboundOptions](registry, TypePaqet, NewInbound)
}

func (o *InboundOptions) validate() (uint16, string, int, int, bool, error) {
	if o.Key == "" {
		return 0, "", 0, 0, false, E.New("paqet: key is required")
	}
	port := o.ListenPort
	if port == 0 {
		port = 9999
	}
	mode := o.KCPMode
	if mode == "" {
		mode = "fast"
	}
	switch mode {
	case "normal", "fast", "fast2", "fast3":
	default:
		return 0, "", 0, 0, false, E.New("paqet: unsupported kcp_mode ", mode)
	}
	mtu := o.MTU
	if mtu == 0 {
		mtu = 1350
	}
	if mtu < 576 || mtu > 1500 {
		return 0, "", 0, 0, false, E.New("paqet: mtu must be 576..1500")
	}
	connCount := o.Conn
	if connCount <= 0 {
		connCount = 1
	}
	if connCount > 256 {
		return 0, "", 0, 0, false, E.New("paqet: conn must be 1..256")
	}
	manageFW := true
	if o.ManageFirewall != nil {
		manageFW = *o.ManageFirewall
	}
	return port, mode, mtu, connCount, manageFW, nil
}

type Inbound struct {
	inbound.Adapter
	ctx         context.Context
	logger      log.ContextLogger
	router      adapter.ConnectionRouterEx
	detour      string
	opts        InboundOptions
	port        uint16
	kcpMode     string
	mtu         int
	connCount   int
	manageFW    bool
	forwardOnly bool

	mu       sync.Mutex
	cancel   context.CancelFunc
	removeFW func() error
}

func NewInbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options InboundOptions) (adapter.Inbound, error) {
	port, mode, mtu, connCount, manageFW, err := options.validate()
	if err != nil {
		return nil, err
	}
	return &Inbound{
		Adapter:     inbound.NewAdapter(TypePaqet, tag),
		ctx:         ctx,
		logger:      logger,
		router:      router,
		detour:      options.Detour,
		opts:        options,
		port:        port,
		kcpMode:     mode,
		mtu:         mtu,
		connCount:   connCount,
		manageFW:    manageFW,
		forwardOnly: options.ForwardOnly,
	}, nil
}

func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	scope.Add(h.Close)

	netInfo, err := detectNetwork(h.opts.Interface, h.opts.LocalIP, h.opts.RouterMAC)
	if err != nil {
		return E.Cause(err, "paqet: network auto-detection")
	}

	cfg, err := conf.BuildServerConf(conf.ServerParams{
		Port:        h.port,
		Key:         h.opts.Key,
		KCPMode:     h.kcpMode,
		MTU:         h.mtu,
		Conn:        h.connCount,
		Interface:   netInfo.Interface,
		LocalIP:     netInfo.LocalIP,
		RouterMAC:   netInfo.RouterMAC,
		LocalFlags:  h.opts.LocalFlags,
		RemoteFlags: h.opts.RemoteFlags,
	})
	if err != nil {
		return E.Cause(err, "paqet: build config")
	}

	var removeFW func() error
	if h.manageFW {
		removeFW, err = installFirewall(h.port)
		if err != nil {
			return E.Cause(err, "paqet: install iptables RST-suppression rules")
		}
	}

	srv, err := server.New(cfg)
	if err != nil {
		if removeFW != nil {
			_ = removeFW()
		}
		return E.Cause(err, "paqet: create server")
	}

	runCtx, cancel := context.WithCancel(h.ctx)
	if err := srv.StartWithRouter(runCtx, h.forwardOnly, h.routeTCP); err != nil {
		cancel()
		if removeFW != nil {
			_ = removeFW()
		}
		return E.Cause(err, "paqet: start raw-TCP KCP server")
	}

	h.mu.Lock()
	h.cancel = cancel
	h.removeFW = removeFW
	h.mu.Unlock()

	h.logger.Info("paqet inbound ", h.Tag(), " listening on ", netInfo.Interface, " ", netInfo.LocalIP, ":", h.port, " (kcp=", h.kcpMode, ", gw=", netInfo.RouterMAC, ")")
	return nil
}

func (h *Inbound) routeTCP(ctx context.Context, strm tnet.Strm, target string) {
	dest := M.ParseSocksaddr(target)
	if !dest.IsValid() {
		_ = strm.Close()
		return
	}
	src := M.SocksaddrFromNet(strm.RemoteAddr())
	rctx := log.ContextWithNewID(ctx)
	metadata := adapter.InboundContext{
		Inbound:     h.Tag(),
		InboundType: h.Type(),
		//nolint:staticcheck
		InboundDetour: h.detour,
		Source:        src,
		Destination:   dest,
	}
	h.router.RouteConnectionEx(rctx, strm, metadata, N.OnceClose(func(error) {
		_ = strm.Close()
	}))
}

func (h *Inbound) Close() error {
	h.mu.Lock()
	cancel := h.cancel
	removeFW := h.removeFW
	h.cancel, h.removeFW = nil, nil
	h.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if removeFW != nil {
		_ = removeFW()
	}
	return nil
}
