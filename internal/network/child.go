package network

import (
	"net"
	"github.com/vishvananda/netlink"
	"github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func SetChild(childName string) {
	// lo, err := netlink.LinkByName("lo")
	// util.Must(err)
	// util.Must(netlink.LinkSetUp(lo))

	link, err := netlink.LinkByName(childName)
	util.Must(err)
	util.Must(netlink.LinkSetName(link, "eth0"))
	
	eth0, err := netlink.LinkByName("eth0")
	util.Must(netlink.LinkSetUp(eth0))
	addr, err := netlink.ParseAddr(ChildIP)
	util.Must(err)
	util.Must(netlink.AddrAdd(eth0, addr))
	route := &netlink.Route{LinkIndex: eth0.Attrs().Index, Gw: net.ParseIP(Gateway),}
	util.Must(netlink.RouteAdd(route))
}