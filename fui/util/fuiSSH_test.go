package util

import (
	"strings"
	"testing"
)

func TestSSHLinkAndOut(t *testing.T) {
	user := map[string]interface{}{"user": "alice", "password": "pw!"}
	in := map[string]interface{}{"client_uot": true}
	addrs := []map[string]interface{}{
		{"server": "vpn.example.com", "server_port": 2222.0, "remark": "DE-SSH"},
	}
	links := sshLink(user, in, addrs)
	if len(links) != 1 {
		t.Fatalf("got %d links, want 1", len(links))
	}
	if !strings.HasPrefix(links[0], "ssh://alice:pw%21@vpn.example.com:2222") || !strings.Contains(links[0], "uot=1") || !strings.HasSuffix(links[0], "#DE-SSH") {
		t.Fatalf("unexpected ssh link: %q", links[0])
	}

	out := map[string]interface{}{"type": "ssh", "tag": "ssh-in", "server": "vpn.example.com", "server_port": 2222, "host_key": "secret"}
	SSHOut(&out, in)
	if _, leaked := out["host_key"]; leaked {
		t.Fatal("SSHOut must strip server host_key")
	}
	if uot, ok := out["udp_over_tcp"].(map[string]interface{}); !ok || uot["enabled"] != true {
		t.Fatalf("expected udp_over_tcp enabled, got %#v", out["udp_over_tcp"])
	}
}

func TestPaqetLinkAndOut(t *testing.T) {
	in := map[string]interface{}{
		"client_addr": "198.51.100.10:1080",
		"client_user": "pq",
		"client_pass": "sec",
	}
	links := paqetLink(in, "IranRelay")
	if len(links) != 1 || !strings.HasPrefix(links[0], "socks5://pq:sec@198.51.100.10:1080#") {
		t.Fatalf("unexpected paqet link: %#v", links)
	}

	out := map[string]interface{}{"type": "paqet", "tag": "relay1"}
	PaqetOut(&out, in)
	if out["type"] != "paqet" || out["server"] != "198.51.100.10" || out["server_port"] != 1080 {
		t.Fatalf("unexpected PaqetOut: %#v", out)
	}
	FuiFixOutbound(out)
	if out["type"] != "socks" {
		t.Fatalf("expected FuiFixOutbound to convert paqet -> socks, got %v", out["type"])
	}
}
