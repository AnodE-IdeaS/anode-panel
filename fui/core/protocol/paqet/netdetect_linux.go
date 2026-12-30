//go:build linux

package paqet

import (
	"fmt"
	"net"
	"os"
	"time"
)

type detectedNet struct {
	Interface string
	LocalIP   string
	RouterMAC string
}

// detectNetwork fills any omitted interface, local IPv4, or default gateway MAC
// from the Linux routing and ARP tables so operators do not have to look them up.
func detectNetwork(wantIface, wantIP, wantMAC string) (detectedNet, error) {
	out := detectedNet{
		Interface: wantIface,
		LocalIP:   wantIP,
		RouterMAC: wantMAC,
	}

	var gwIP string
	if out.Interface == "" || out.RouterMAC == "" {
		if data, err := os.ReadFile("/proc/net/route"); err == nil {
			defIface, defGW := parseDefaultRoute(string(data))
			if out.Interface == "" {
				out.Interface = defIface
			}
			gwIP = defGW
		}
	}
	if out.Interface == "" {
		return out, fmt.Errorf("could not auto-detect default network interface; set interface explicitly")
	}

	if out.LocalIP == "" {
		iface, err := net.InterfaceByName(out.Interface)
		if err != nil {
			return out, fmt.Errorf("interface %q not found: %w", out.Interface, err)
		}
		addrs, err := iface.Addrs()
		if err != nil {
			return out, err
		}
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok {
				if v4 := ipNet.IP.To4(); v4 != nil && !v4.IsLoopback() {
					out.LocalIP = v4.String()
					break
				}
			}
		}
	}
	if out.LocalIP == "" {
		return out, fmt.Errorf("no IPv4 address found on interface %q; set local_ip explicitly", out.Interface)
	}

	if out.RouterMAC == "" && gwIP != "" {
		if data, err := os.ReadFile("/proc/net/arp"); err == nil {
			out.RouterMAC = parseARPMAC(string(data), gwIP, out.Interface)
		}
		// If ARP table is cold, trigger a harmless UDP packet to wake neighbor resolution.
		if out.RouterMAC == "" {
			if c, err := net.DialTimeout("udp4", net.JoinHostPort(gwIP, "53"), 200*time.Millisecond); err == nil {
				_, _ = c.Write([]byte{0})
				_ = c.Close()
				time.Sleep(150 * time.Millisecond)
				if data, err := os.ReadFile("/proc/net/arp"); err == nil {
					out.RouterMAC = parseARPMAC(string(data), gwIP, out.Interface)
				}
			}
		}
	}
	if out.RouterMAC == "" {
		return out, fmt.Errorf("could not auto-detect gateway MAC for %s on %s; set router_mac explicitly", gwIP, out.Interface)
	}
	return out, nil
}
