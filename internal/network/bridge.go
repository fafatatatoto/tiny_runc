package network

import (
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
	// "github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func make_bridge(name string, ip string) (netlink.Link, error) {
	bridge, err := netlink.LinkByName(name)
	if err != nil {
        bridge = &netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: name}}
        if err := netlink.LinkAdd(bridge); err != nil {
            return nil, err
        }
        bridge, err = netlink.LinkByName(name)
        if err != nil {
            return nil, err
        }
    }
	addr, err := netlink.ParseAddr(ip)
	if err != nil {
		return nil, err
	}
	addrs, _ := netlink.AddrList(bridge, unix.AF_INET)
	has := false
	for _, a := range addrs {
		if a.IPNet.String() == addr.IPNet.String() {
			has = true
			break
		}
	}
	if !has {
		err := netlink.AddrAdd(bridge, addr)
		if err != nil {
			return nil, err
		}
	}
	err = netlink.LinkSetUp(bridge)
	if err != nil {
		return nil, err
	}
	return bridge, nil
}