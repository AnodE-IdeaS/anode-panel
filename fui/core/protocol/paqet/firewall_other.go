//go:build !linux

package paqet

func installFirewall(_ uint16) (func() error, error) {
	return func() error { return nil }, nil
}
