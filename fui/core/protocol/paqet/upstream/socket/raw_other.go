//go:build !linux

package socket

import (
	"errors"
	"net"
)

var errTimeout = errors.New("socket: read timeout")
var errUnsupported = errors.New("paqet raw AF_PACKET socket is only supported on Linux")

type rawHandle struct{}

func openRawHandle(_ *net.Interface, _ int, _ bool, _ uint16) (*rawHandle, error) {
	return nil, errUnsupported
}

func (h *rawHandle) WritePacketData(_ []byte) error { return errUnsupported }
func (h *rawHandle) ReadPacketData() ([]byte, error) { return nil, errUnsupported }
func (h *rawHandle) Close() {}
