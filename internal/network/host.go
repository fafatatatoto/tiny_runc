package network

import (
	"os"
	"strconv"
	"github.com/vishvananda/netlink"
	"github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func SetHost(containerPID int, pipeWrite *os.File) {
	bridge, err := make_bridge(BridgeName, BridgeCIDR)
	util.Must(err)
	enableForwardAndNAT(Subnet)
	id := strconv.Itoa(containerPID)
	hostName := "vh_" + id
	childName := "vc_" + id
	veth := &netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{
			Name: hostName,
		}, 
		PeerName: childName,
	}
	util.Must(netlink.LinkAdd(veth));

	vc, err := netlink.LinkByName(childName)
	util.Must(err)
	util.Must(netlink.LinkSetDown(vc))
	util.Must(netlink.LinkSetNsPid(vc, containerPID))
	
	vh, err := netlink.LinkByName(hostName)
	util.Must(err)
	util.Must(netlink.LinkSetMaster(vh, bridge))
	util.Must(netlink.LinkSetUp(vh))

	_, err = pipeWrite.Write([]byte(childName))
	util.Must(err)
	util.Must(pipeWrite.Close())
}