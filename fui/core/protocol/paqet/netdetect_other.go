//go:build !linux

package paqet

import "fmt"

type detectedNet struct {
	Interface string
	LocalIP   string
	RouterMAC string
}

func detectNetwork(wantIface, wantIP, wantMAC string) (detectedNet, error) {
	if wantIface == "" || wantIP == "" || wantMAC == "" {
		return detectedNet{}, fmt.Errorf("paqet auto-detection is only supported on Linux")
	}
	return detectedNet{Interface: wantIface, LocalIP: wantIP, RouterMAC: wantMAC}, nil
}
