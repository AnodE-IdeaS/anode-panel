// Package ssh implements a strictly proxy-only SSH inbound inside AnodE Panel's
// sing-box core (100% pure Go via golang.org/x/crypto/ssh).
//
// Security model (matching Hiddify Manager's proxy-only SSH design, without
// touching /etc/ssh/sshd_config or creating Linux OS user accounts):
//   - ONLY accepts "direct-tcpip" forwarding channels (TCP & sing-box UoT).
//   - Explicitly REJECTS every "session", "shell", "exec", "pty-req",
//     "subsystem" (SFTP), and global request ("tcpip-forward", etc.).
//   - Authenticates each client using its AnodE Panel username + password (or
//     optional authorized public key) and tags the context with auth.ContextWithUser
//     so per-client traffic accounting and Iran routing rules apply identically
//     to VLESS/Trojan/TrustTunnel.
package ssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/common/listener"
	"github.com/sagernet/sing-box/common/uot"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/auth"
	"github.com/sagernet/sing/common/bufio/deadline"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"

	gossh "golang.org/x/crypto/ssh"
)

const TypeSSH = "ssh"

type SSHUser struct {
	User      string `json:"user,omitempty"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
}

func (u SSHUser) name() string {
	if u.User != "" {
		return u.User
	}
	return u.Username
}

// InboundOptions configures a proxy-only SSH inbound.
type InboundOptions struct {
	option.ListenOptions
	Users         []SSHUser `json:"users,omitempty"`
	HostKey       string    `json:"host_key,omitempty"`
	ServerVersion string    `json:"server_version,omitempty"`
	// Client hint (not used by server): advertise UDP-over-TCP in client links/JSON.
	ClientUOT bool `json:"client_uot,omitempty"`
}

func RegisterInbound(registry *inbound.Registry) {
	inbound.Register[InboundOptions](registry, TypeSSH, NewInbound)
}

type Inbound struct {
	inbound.Adapter
	ctx          context.Context
	router       adapter.ConnectionRouterEx
	logger       log.ContextLogger
	detour       string
	listener     *listener.Listener
	tcpListener  net.Listener
	serverConfig *gossh.ServerConfig
}

func NewInbound(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options InboundOptions) (adapter.Inbound, error) {
	userMap := make(map[string]SSHUser, len(options.Users))
	for _, u := range options.Users {
		if n := u.name(); n != "" {
			userMap[n] = u
		}
	}

	sv := strings.TrimSpace(options.ServerVersion)
	if sv == "" {
		sv = "SSH-2.0-OpenSSH_9.6"
	} else if !strings.HasPrefix(sv, "SSH-2.0-") {
		sv = "SSH-2.0-" + sv
	}

	cfg := &gossh.ServerConfig{
		ServerVersion: sv,
		MaxAuthTries:  6,
		PasswordCallback: func(c gossh.ConnMetadata, pass []byte) (*gossh.Permissions, error) {
			u, ok := userMap[c.User()]
			if !ok || u.Password == "" {
				return nil, errors.New("invalid credentials")
			}
			if subtle.ConstantTimeCompare([]byte(u.Password), pass) != 1 {
				return nil, errors.New("invalid credentials")
			}
			return &gossh.Permissions{
				Extensions: map[string]string{"user": c.User()},
			}, nil
		},
		PublicKeyCallback: func(c gossh.ConnMetadata, key gossh.PublicKey) (*gossh.Permissions, error) {
			u, ok := userMap[c.User()]
			if !ok || strings.TrimSpace(u.PublicKey) == "" {
				return nil, errors.New("invalid credentials")
			}
			parsed, _, _, _, err := gossh.ParseAuthorizedKey([]byte(u.PublicKey))
			if err != nil {
				return nil, errors.New("invalid credentials")
			}
			if subtle.ConstantTimeCompare(parsed.Marshal(), key.Marshal()) != 1 {
				return nil, errors.New("invalid credentials")
			}
			return &gossh.Permissions{
				Extensions: map[string]string{"user": c.User()},
			}, nil
		},
	}

	signer, err := loadOrGenerateHostKey(options.HostKey)
	if err != nil {
		return nil, E.Cause(err, "ssh: load host key")
	}
	cfg.AddHostKey(signer)

	in := &Inbound{
		Adapter:      inbound.NewAdapter(TypeSSH, tag),
		ctx:          ctx,
		router:       router,
		logger:       logger,
		detour:       options.Detour,
		serverConfig: cfg,
	}
	in.listener = listener.New(listener.Options{
		Context: ctx,
		Logger:  logger,
		Listen:  options.ListenOptions,
	})
	return in, nil
}

func loadOrGenerateHostKey(raw string) (gossh.Signer, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed != "" {
		return gossh.ParsePrivateKey([]byte(trimmed))
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	block, err := gossh.MarshalPrivateKey(priv, "")
	if err != nil {
		return nil, err
	}
	return gossh.ParsePrivateKey(pem.EncodeToMemory(block))
}

func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	scope.Add(h.Close)
	ln, err := h.listener.ListenTCP()
	if err != nil {
		return err
	}
	h.tcpListener = ln
	go h.acceptLoop(ln)
	return nil
}

func (h *Inbound) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) || h.ctx.Err() != nil {
				return
			}
			continue
		}
		go h.serveConn(conn)
	}
}

func (h *Inbound) Close() error {
	return common.Close(h.tcpListener)
}

func (h *Inbound) serveConn(conn net.Conn) {
	defer conn.Close()
	ctx := log.ContextWithNewID(h.ctx)
	metadata := adapter.InboundContext{
		Inbound:       h.Tag(),
		InboundType:   TypeSSH,
		InboundDetour: h.detour,
		Source:        M.SocksaddrFromNet(conn.RemoteAddr()),
	}

	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	sshConn, chans, reqs, err := gossh.NewServerConn(conn, h.serverConfig)
	if err != nil {
		h.logger.DebugContext(ctx, "ssh handshake failed from ", conn.RemoteAddr(), ": ", err)
		return
	}
	_ = conn.SetDeadline(time.Time{})
	defer sshConn.Close()

	username := sshConn.User()
	if sshConn.Permissions != nil && sshConn.Permissions.Extensions["user"] != "" {
		username = sshConn.Permissions.Extensions["user"]
	}

	// Reject every global request (tcpip-forward, keepalive, etc.) cleanly.
	go func() {
		for req := range reqs {
			if req.WantReply {
				_ = req.Reply(false, nil)
			}
		}
	}()

	for newChan := range chans {
		// Strictly proxy-only: refuse shell, exec, sftp, and every non-forwarding channel.
		if newChan.ChannelType() != "direct-tcpip" {
			_ = newChan.Reject(gossh.Prohibited, "proxy-only ssh server: shell/exec/sftp disabled")
			continue
		}
		var payload struct {
			DestAddr string
			DestPort uint32
			OrigAddr string
			OrigPort uint32
		}
		if err := gossh.Unmarshal(newChan.ExtraData(), &payload); err != nil || payload.DestPort == 0 || payload.DestPort > 65535 {
			_ = newChan.Reject(gossh.ConnectionFailed, "invalid direct-tcpip destination")
			continue
		}
		ch, chReqs, err := newChan.Accept()
		if err != nil {
			continue
		}
		go gossh.DiscardRequests(chReqs)
		go h.handleDirectTCPIP(ctx, sshConn, ch, username, metadata, payload.DestAddr, uint16(payload.DestPort))
	}
}

func (h *Inbound) handleDirectTCPIP(
	ctx context.Context,
	sshConn *gossh.ServerConn,
	ch gossh.Channel,
	username string,
	baseMeta adapter.InboundContext,
	destHost string,
	destPort uint16,
) {
	chConn := &sshChannelConn{
		Channel:    ch,
		localAddr:  sshConn.LocalAddr(),
		remoteAddr: sshConn.RemoteAddr(),
	}
	userCtx := auth.ContextWithUser(ctx, username)
	meta := baseMeta
	meta.Inbound = h.Tag()
	meta.InboundType = TypeSSH
	meta.InboundDetour = h.detour
	meta.User = username
	meta.Destination = M.ParseSocksaddrHostPort(destHost, destPort)

	if destHost == uot.MagicAddress || destHost == uot.LegacyMagicAddress {
		uotReq, err := uot.ReadRequest(chConn)
		if err != nil {
			_ = chConn.Close()
			return
		}
		meta.Network = N.NetworkUDP
		meta.Destination = uotReq.Destination
		pktConn := uot.NewLazyConn(chConn, uotReq)
		h.router.RoutePacketConnectionEx(userCtx, pktConn, meta, nil)
		return
	}

	meta.Network = N.NetworkTCP
	h.router.RouteConnectionEx(userCtx, deadline.NewConn(chConn), meta, nil)
}

type sshChannelConn struct {
	gossh.Channel
	localAddr  net.Addr
	remoteAddr net.Addr
}

func (c *sshChannelConn) LocalAddr() net.Addr                { return c.localAddr }
func (c *sshChannelConn) RemoteAddr() net.Addr               { return c.remoteAddr }
func (c *sshChannelConn) SetDeadline(_ time.Time) error      { return nil }
func (c *sshChannelConn) SetReadDeadline(_ time.Time) error  { return nil }
func (c *sshChannelConn) SetWriteDeadline(_ time.Time) error { return nil }
func (c *sshChannelConn) CloseWrite() error                  { return c.Channel.CloseWrite() }

// GenerateHostKeyPEM generates a fresh OpenSSH-formatted Ed25519 private key PEM.
func GenerateHostKeyPEM() (string, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", fmt.Errorf("generate ed25519 host key: %w", err)
	}
	block, err := gossh.MarshalPrivateKey(priv, "")
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(block)), nil
}

var _ io.ReadWriteCloser = (*sshChannelConn)(nil)
