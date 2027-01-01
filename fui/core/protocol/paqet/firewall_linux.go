//go:build linux

package paqet

import (
	"fmt"
	"os/exec"
	"strconv"
)

// installFirewall installs iptables NOTRACK and RST-drop rules for the Paqet
// raw-TCP listen port so the Linux kernel does not interfere with raw frames.
// Returns a cleanup function that removes every rule added.
func installFirewall(port uint16) (func() error, error) {
	p := strconv.Itoa(int(port))
	rules := [][]string{
		{"-t", "raw", "-I", "PREROUTING", "-p", "tcp", "--dport", p, "-j", "NOTRACK"},
		{"-t", "raw", "-I", "OUTPUT", "-p", "tcp", "--sport", p, "-j", "NOTRACK"},
		{"-t", "mangle", "-I", "OUTPUT", "-p", "tcp", "--sport", p, "--tcp-flags", "RST", "RST", "-j", "DROP"},
	}

	var applied [][]string
	rollback := func() {
		for i := len(applied) - 1; i >= 0; i-- {
			del := append([]string(nil), applied[i]...)
			del[2] = "-D"
			_ = exec.Command("iptables", del...).Run()
		}
	}

	for _, r := range rules {
		check := append([]string(nil), r...)
		check[2] = "-C"
		if exec.Command("iptables", check...).Run() == nil {
			continue
		}
		if out, err := exec.Command("iptables", r...).CombinedOutput(); err != nil {
			rollback()
			return nil, fmt.Errorf("iptables %v: %w (%s)", r, err, string(out))
		}
		applied = append(applied, r)
	}

	return func() error {
		rollback()
		return nil
	}, nil
}
