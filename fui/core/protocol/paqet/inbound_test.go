package paqet

import (
	"testing"

	"github.com/sagernet/sing-box/option"
)

func TestPaqetOptionsValidation(t *testing.T) {
	bad := InboundOptions{ListenOptions: option.ListenOptions{ListenPort: 9999}}
	if _, _, _, _, _, err := bad.validate(); err == nil {
		t.Fatal("expected error for missing key")
	}

	ok := InboundOptions{
		ListenOptions: option.ListenOptions{ListenPort: 9999},
		Key:           "my-secret-paqet-key",
	}
	port, mode, mtu, conn, manageFW, err := ok.validate()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if port != 9999 || mode != "fast" || mtu != 1350 || conn != 1 || !manageFW {
		t.Fatalf("unexpected defaults: port=%d mode=%s mtu=%d conn=%d fw=%v", port, mode, mtu, conn, manageFW)
	}
}

func TestParseProcNetTables(t *testing.T) {
	route := "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
		"eth0\t00000000\t0101A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" +
		"eth0\t0001A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n"
	iface, gw := parseDefaultRoute(route)
	if iface != "eth0" || gw != "192.168.1.1" {
		t.Fatalf("got iface=%q gw=%q, want eth0 / 192.168.1.1", iface, gw)
	}

	arp := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		"192.168.1.1      0x1         0x2         aa:bb:cc:dd:ee:ff     *        eth0\n"
	mac := parseARPMAC(arp, "192.168.1.1", "eth0")
	if mac != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("got mac=%q, want aa:bb:cc:dd:ee:ff", mac)
	}
}
