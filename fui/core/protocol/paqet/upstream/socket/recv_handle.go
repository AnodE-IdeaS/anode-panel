package socket

import (
	"fmt"
	"net/netip"
	"sync"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"

	"github.com/alireza0/s-ui/core/protocol/paqet/upstream/conf"
)

type decoder struct {
	parser  *gopacket.DecodingLayerParser
	eth     layers.Ethernet
	ip4     layers.IPv4
	ip6     layers.IPv6
	tcp     layers.TCP
	decoded []gopacket.LayerType
}

type RecvHandle struct {
	handle  *rawHandle
	dstPort layers.TCPPort
	dPool   sync.Pool
	mu      sync.Mutex
}

func NewRecvHandle(cfg *conf.Network) (*RecvHandle, error) {
	handle, err := openRawHandle(cfg.Interface, cfg.PCAP.Sockbuf, true, uint16(cfg.Port))
	if err != nil {
		return nil, fmt.Errorf("failed to open raw receive handle: %w", err)
	}

	h := &RecvHandle{
		handle:  handle,
		dstPort: layers.TCPPort(cfg.Port),
	}
	h.dPool.New = func() any {
		d := &decoder{decoded: make([]gopacket.LayerType, 0, 4)}
		d.parser = gopacket.NewDecodingLayerParser(layers.LayerTypeEthernet, &d.eth, &d.ip4, &d.ip6, &d.tcp)
		d.parser.IgnoreUnsupported = true
		return d
	}
	return h, nil
}

func (h *RecvHandle) Read(data []byte) (int, netip.AddrPort, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.handle == nil {
		return 0, netip.AddrPort{}, errTimeout
	}
	zdata, err := h.handle.ReadPacketData()
	if err != nil {
		return 0, netip.AddrPort{}, err
	}

	d := h.dPool.Get().(*decoder)
	defer h.dPool.Put(d)

	if err := d.parser.DecodeLayers(zdata, &d.decoded); err != nil {
		return 0, netip.AddrPort{}, errNoPayload
	}

	var ip netip.Addr
	var port uint16
	var payload []byte
	var matchedTCP bool
	for _, t := range d.decoded {
		switch t {
		case layers.LayerTypeIPv4:
			ip, _ = netip.AddrFromSlice(d.ip4.SrcIP)
		case layers.LayerTypeIPv6:
			ip, _ = netip.AddrFromSlice(d.ip6.SrcIP)
		case layers.LayerTypeTCP:
			if d.tcp.DstPort != h.dstPort {
				return 0, netip.AddrPort{}, errNoPayload
			}
			matchedTCP = true
			port = uint16(d.tcp.SrcPort)
			payload = d.tcp.Payload
		}
	}

	if !matchedTCP || !ip.IsValid() || len(payload) == 0 {
		return 0, netip.AddrPort{}, errNoPayload
	}

	return copy(data, payload), netip.AddrPortFrom(ip, port), nil
}

func (h *RecvHandle) Close() {
	if h.handle != nil {
		h.handle.Close()
	}
}
