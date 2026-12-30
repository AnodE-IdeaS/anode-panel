package paqet

import (
	"encoding/binary"
	"encoding/hex"
	"net"
	"strings"
)

// parseDefaultRoute parses Linux /proc/net/route content and returns the
// default-route interface name and IPv4 gateway string.
func parseDefaultRoute(content string) (ifaceName string, gatewayIP string) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 8 || fields[0] == "Iface" {
			continue
		}
		// Destination == 00000000 means default route (0.0.0.0/0).
		if fields[1] != "00000000" {
			continue
		}
		gwBytes, err := hex.DecodeString(fields[2])
		if err != nil || len(gwBytes) != 4 {
			continue
		}
		// /proc/net/route stores IPv4 addresses in host byte order (little-endian on x86_64/arm64).
		v := binary.LittleEndian.Uint32(gwBytes)
		gw := net.IPv4(byte(v), byte(v>>8), byte(v>>16), byte(v>>24)).String()
		return fields[0], gw
	}
	return "", ""
}

// parseARPMAC parses Linux /proc/net/arp content and returns the hardware MAC
// address for targetIP (optionally matching ifaceName if non-empty).
func parseARPMAC(content, targetIP, ifaceName string) string {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 || fields[0] == "IP" {
			continue
		}
		if fields[0] != targetIP {
			continue
		}
		if ifaceName != "" && fields[5] != ifaceName {
			continue
		}
		mac := fields[3]
		if mac == "" || mac == "00:00:00:00:00:00" {
			continue
		}
		if _, err := net.ParseMAC(mac); err == nil {
			return mac
		}
	}
	return ""
}
