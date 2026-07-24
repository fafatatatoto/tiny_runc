package network

import (
    "fmt"
	"os"
	"os/exec"
	// "github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func enableForwardAndNAT(subnet string) {
    if err := os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0644); err != nil {
        fmt.Fprintf(os.Stderr, "warn: ip_forward: %v\n", err)
    }

    iptables, err := exec.LookPath("iptables")
    if err != nil {
        for _, p := range []string{"/usr/sbin/iptables", "/sbin/iptables"} {
            if _, e := os.Stat(p); e == nil {
                iptables = p
                err = nil
                break
            }
        }
    }
    if err != nil || iptables == "" {
        fmt.Fprintln(os.Stderr, "warn: iptables not found; skip NAT (LAN only)")
        return
    }

    check := exec.Command(iptables, "-t", "nat", "-C", "POSTROUTING",
        "-s", subnet, "!", "-o", BridgeName, "-j", "MASQUERADE")
    if check.Run() != nil {
        add := exec.Command(iptables, "-t", "nat", "-A", "POSTROUTING",
            "-s", subnet, "!", "-o", BridgeName, "-j", "MASQUERADE")
        if err := add.Run(); err != nil {
            fmt.Fprintf(os.Stderr, "warn: MASQUERADE failed: %v\n", err)
        }
    }
}