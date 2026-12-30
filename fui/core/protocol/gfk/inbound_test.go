package gfk

import (
	"testing"

	"github.com/sagernet/sing-box/option"
)

func TestGFKOptionsValidation(t *testing.T) {
	// Missing key must fail
	bad := InboundOptions{ListenOptions: option.ListenOptions{ListenPort: 45000}}
	if _, _, err := bad.normalized(); err == nil {
		t.Fatal("expected error for missing key")
	}

	// Valid defaults
	ok := InboundOptions{
		ListenOptions: option.ListenOptions{ListenPort: 45000},
		Key:           "super-secret-gfk-key",
	}
	cfg, manageFW, err := ok.normalized()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !manageFW {
		t.Fatal("expected manage_firewall default true")
	}
	if cfg.Carrier.ServerPort != 45000 || cfg.Carrier.ServerPortSpan != 8 {
		t.Fatalf("unexpected port/span: %d / %d", cfg.Carrier.ServerPort, cfg.Carrier.ServerPortSpan)
	}
	if cfg.Carrier.SeqMode != "random" {
		t.Fatalf("expected default seq_mode random, got %q", cfg.Carrier.SeqMode)
	}
	if !cfg.Server.AllowSocks5 {
		t.Fatal("expected allow_socks5 default true")
	}

	// Reject syn flag
	synBad := ok
	synBad.TCPFlags = []string{"syn"}
	if _, _, err := synBad.normalized(); err == nil {
		t.Fatal("expected syn tcp_flag to be rejected")
	}
}
