package util

// F-UI / AnodE Panel: link & client outbound generators for Proxy-Only SSH and Paqet.
//
//   - SSH: emits standard ssh://user:pass@server:port#remark links (read by AnodE /
//     Hiddify v6.4.0+) and native sing-box "type": "ssh" outbounds.
//   - Paqet: emits a socks5:// link and sing-box "type": "socks" outbound (converted
//     in FuiFixOutbound from internal "type": "paqet") pointing at the configured
//     client_addr (Iran relay SOCKS5 or local Paqet client 127.0.0.1:1080) so Paqet
//     appears directly in AnodE's proxy list with a PAQET / KCP badge.

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

func sshUserPass(user map[string]interface{}) (string, string) {
	u, _ := user["user"].(string)
	if u == "" {
		u, _ = user["username"].(string)
	}
	p, _ := user["password"].(string)
	return strings.TrimSpace(u), p
}

// sshLink writes one ssh:// link per inbound address.
func sshLink(user map[string]interface{}, inbound map[string]interface{}, addrs []map[string]interface{}) []string {
	username, password := sshUserPass(user)
	if username == "" || password == "" {
		return nil
	}
	uot, _ := inbound["client_uot"].(bool)
	var links []string
	for _, addr := range addrs {
		server := fuiString(addr, "server")
		port := fuiPort(addr, "server_port")
		if server == "" || port < 1 || port > 65535 {
			continue
		}
		remark := fuiString(addr, "remark")
		u := url.URL{
			Scheme:   "ssh",
			User:     url.UserPassword(username, password),
			Host:     net.JoinHostPort(server, strconv.Itoa(port)),
			Fragment: remark,
		}
		if uot {
			q := url.Values{}
			q.Set("uot", "1")
			u.RawQuery = q.Encode()
		}
		links = append(links, u.String())
	}
	return links
}

// SSHOut fills the client outbound (out_json) for an SSH inbound in sing-box format.
func SSHOut(out *map[string]interface{}, inbound map[string]interface{}) {
	for key := range *out {
		switch key {
		case "type", "tag", "server", "server_port":
		default:
			delete(*out, key)
		}
	}
	if uot, _ := inbound["client_uot"].(bool); uot {
		(*out)["udp_over_tcp"] = map[string]interface{}{"enabled": true}
	}
}

func paqetClientHostPort(inbound map[string]interface{}) (string, int) {
	raw := fuiString(inbound, "client_addr")
	if raw == "" {
		return "127.0.0.1", 1080
	}
	host, portStr, err := net.SplitHostPort(raw)
	if err != nil {
		return raw, 1080
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || p < 1 || p > 65535 {
		p = 1080
	}
	if host == "" {
		host = "127.0.0.1"
	}
	return host, p
}

// paqetLink writes a socks5:// link pointing to the configured Paqet entry
// (Iran relay or local Paqet client 127.0.0.1:1080) so AnodE displays it in
// the proxy list.
func paqetLink(inbound map[string]interface{}, remark string) []string {
	host, port := paqetClientHostPort(inbound)
	user := fuiString(inbound, "client_user")
	pass := fuiString(inbound, "client_pass")
	label := remark
	if !strings.Contains(strings.ToLower(label), "paqet") {
		if label == "" {
			label = "Paqet"
		} else {
			label = "Paqet · " + label
		}
	}
	u := url.URL{
		Scheme:   "socks5",
		Host:     net.JoinHostPort(host, strconv.Itoa(port)),
		Fragment: label,
	}
	if user != "" {
		u.User = url.UserPassword(user, pass)
	}
	return []string{u.String()}
}

// PaqetOut fills the client outbound (out_json) for a Paqet inbound.
// Kept as type "paqet" until FuiFixOutbound converts it to sing-box "socks"
// so client["socks"] credentials do not overwrite Paqet's own settings.
func PaqetOut(out *map[string]interface{}, inbound map[string]interface{}) {
	for key := range *out {
		switch key {
		case "type", "tag":
		default:
			delete(*out, key)
		}
	}
	host, port := paqetClientHostPort(inbound)
	(*out)["type"] = "paqet"
	(*out)["server"] = host
	(*out)["server_port"] = port
	(*out)["version"] = "5"
	if user := fuiString(inbound, "client_user"); user != "" {
		(*out)["username"] = user
		(*out)["password"] = fuiString(inbound, "client_pass")
	}
	tag, _ := (*out)["tag"].(string)
	if !strings.Contains(strings.ToLower(tag), "paqet") {
		if tag == "" {
			tag = "Paqet"
		} else {
			tag = fmt.Sprintf("Paqet · %s", tag)
		}
		(*out)["tag"] = tag
	}
}
