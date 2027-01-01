package ssh

import (
	"net"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

func TestGenerateAndLoadHostKey(t *testing.T) {
	pemStr, err := GenerateHostKeyPEM()
	if err != nil {
		t.Fatalf("GenerateHostKeyPEM: %v", err)
	}
	if !strings.Contains(pemStr, "OPENSSH PRIVATE KEY") {
		t.Fatalf("unexpected PEM format: %q", pemStr[:min(40, len(pemStr))])
	}
	if _, err := loadOrGenerateHostKey(pemStr); err != nil {
		t.Fatalf("loadOrGenerateHostKey(pem): %v", err)
	}
	if _, err := loadOrGenerateHostKey(""); err != nil {
		t.Fatalf("loadOrGenerateHostKey(auto): %v", err)
	}
}

func TestProxyOnlyRejectsSession(t *testing.T) {
	signer, err := loadOrGenerateHostKey("")
	if err != nil {
		t.Fatalf("host key: %v", err)
	}
	srvCfg := &gossh.ServerConfig{
		ServerVersion: "SSH-2.0-OpenSSH_9.6",
		PasswordCallback: func(c gossh.ConnMetadata, pass []byte) (*gossh.Permissions, error) {
			if c.User() == "alice" && string(pass) == "secret" {
				return &gossh.Permissions{}, nil
			}
			return nil, gossh.ErrNoAuth
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		c2, err := ln.Accept()
		if err != nil {
			return
		}
		defer c2.Close()
		sc, chans, reqs, err := gossh.NewServerConn(c2, srvCfg)
		if err != nil {
			return
		}
		defer sc.Close()
		go gossh.DiscardRequests(reqs)
		for nc := range chans {
			if nc.ChannelType() != "direct-tcpip" {
				_ = nc.Reject(gossh.Prohibited, "proxy-only ssh server: shell/exec/sftp disabled")
			}
		}
	}()

	cliCfg := &gossh.ClientConfig{
		User:            "alice",
		Auth:            []gossh.AuthMethod{gossh.Password("secret")},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Second,
	}
	c1, err := net.DialTimeout("tcp", ln.Addr().String(), 3*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer c1.Close()
	cc, chs, rqs, err := gossh.NewClientConn(c1, ln.Addr().String(), cliCfg)
	if err != nil {
		t.Fatalf("client handshake: %v", err)
	}
	client := gossh.NewClient(cc, chs, rqs)
	defer client.Close()

	if sess, err := client.NewSession(); err == nil {
		_ = sess.Close()
		t.Fatal("expected shell session to be rejected on proxy-only SSH server")
	} else if !strings.Contains(err.Error(), "proxy-only") {
		t.Fatalf("expected proxy-only rejection error, got: %v", err)
	}
}
