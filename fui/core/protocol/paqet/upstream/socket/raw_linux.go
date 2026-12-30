//go:build linux

package socket

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

var errTimeout = errors.New("socket: read timeout")

type rawHandle struct {
	fd      int
	ifindex int
	closed  atomic.Bool
	mu      sync.Mutex
	buf     []byte
}

func htons(v uint16) uint16 { return (v << 8) | (v >> 8) }

func openRawHandle(iface *net.Interface, sockbuf int, forRecv bool, dstPort uint16) (*rawHandle, error) {
	if iface == nil {
		return nil, fmt.Errorf("network interface is nil")
	}
	proto := int(htons(unix.ETH_P_ALL))
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW, proto)
	if err != nil {
		return nil, fmt.Errorf("AF_PACKET socket (root/CAP_NET_RAW required): %w", err)
	}

	if sockbuf > 0 {
		opt := unix.SO_SNDBUF
		if forRecv {
			opt = unix.SO_RCVBUF
		}
		_ = unix.SetsockoptInt(fd, unix.SOL_SOCKET, opt, sockbuf)
	}
	if forRecv {
		tv := unix.Timeval{Sec: 0, Usec: 100_000} // 100ms timeout so Close & deadlines wake promptly
		_ = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv)
		if dstPort > 0 {
			// Classic BPF filter in kernel: accept only IPv4/IPv6 TCP packets with dst port == dstPort.
			// Drops 99.9% of unrelated NIC traffic in kernel before copying into Go userspace.
			p := uint32(dstPort)
			filter := []unix.SockFilter{
				{Code: 0x28, K: 12},                     // 0: ldh [12] (EtherType)
				{Code: 0x15, Jt: 0, Jf: 7, K: 0x0800},   // 1: jeq #0x0800 (IPv4) -> 2, else -> 9
				{Code: 0x30, K: 23},                     // 2: ldb [23] (IPv4 proto)
				{Code: 0x15, Jt: 0, Jf: 11, K: 6},       // 3: jeq #TCP -> 4, else -> 15 (drop)
				{Code: 0x28, K: 20},                     // 4: ldh [20] (flags+frag)
				{Code: 0x45, Jt: 9, Jf: 0, K: 0x1fff},   // 5: jset #0x1fff -> 15 (drop), else -> 6
				{Code: 0xb1, K: 14},                     // 6: ldxb 4*([14]&0xf) (IPv4 IHL)
				{Code: 0x48, K: 16},                     // 7: ldh [x+16] (TCP dst port)
				{Code: 0x15, Jt: 5, Jf: 6, K: p},        // 8: jeq #port -> 14 (accept), else -> 15
				{Code: 0x15, Jt: 0, Jf: 5, K: 0x86dd},   // 9: jeq #0x86dd (IPv6) -> 10, else -> 15
				{Code: 0x30, K: 20},                     // 10: ldb [20] (IPv6 next header)
				{Code: 0x15, Jt: 0, Jf: 3, K: 6},        // 11: jeq #TCP -> 12, else -> 15
				{Code: 0x28, K: 56},                     // 12: ldh [56] (IPv6 TCP dst port)
				{Code: 0x15, Jt: 0, Jf: 1, K: p},        // 13: jeq #port -> 14 (accept), else -> 15
				{Code: 0x06, K: 0x00040000},             // 14: ret #262144 (accept)
				{Code: 0x06, K: 0},                      // 15: ret #0 (drop)
			}
			fprog := unix.SockFprog{
				Len:    uint16(len(filter)),
				Filter: &filter[0],
			}
			_ = unix.SetsockoptSockFprog(fd, unix.SOL_SOCKET, unix.SO_ATTACH_FILTER, &fprog)
		}
	}

	sll := &unix.SockaddrLinklayer{
		Protocol: htons(unix.ETH_P_ALL),
		Ifindex:  iface.Index,
	}
	if err := unix.Bind(fd, sll); err != nil {
		_ = unix.Close(fd)
		return nil, fmt.Errorf("bind AF_PACKET on %s: %w", iface.Name, err)
	}

	h := &rawHandle{fd: fd, ifindex: iface.Index}
	if forRecv {
		h.buf = make([]byte, 4096)
	}
	return h, nil
}

func (h *rawHandle) WritePacketData(frame []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed.Load() {
		return net.ErrClosed
	}
	sll := &unix.SockaddrLinklayer{
		Ifindex: h.ifindex,
		Halen:   6,
	}
	if len(frame) >= 6 {
		copy(sll.Addr[:6], frame[:6])
	}
	return unix.Sendto(h.fd, frame, 0, sll)
}

func (h *rawHandle) ReadPacketData() ([]byte, error) {
	if h.closed.Load() {
		return nil, net.ErrClosed
	}
	n, sa, err := unix.Recvfrom(h.fd, h.buf, 0)
	if err != nil {
		if h.closed.Load() {
			return nil, net.ErrClosed
		}
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EINTR) {
			return nil, errTimeout
		}
		return nil, err
	}
	if sll, ok := sa.(*unix.SockaddrLinklayer); ok && sll.Pkttype == unix.PACKET_OUTGOING {
		return nil, errNoPayload
	}
	return h.buf[:n], nil
}

func (h *rawHandle) Close() {
	if !h.closed.Swap(true) {
		_ = unix.Close(h.fd)
	}
}
