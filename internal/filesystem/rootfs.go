package filesystem

import (
	"os"
	"syscall"
	"golang.org/x/sys/unix"
	"github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func PivotRoot() {
	rootfs := "./rootfs"
	oldrootfs := rootfs + "/oldrootfs"
	util.Must(syscall.Mkdir(oldrootfs, 0755))
	util.Must(syscall.Mount(rootfs, rootfs, "", syscall.MS_BIND|syscall.MS_REC, ""))
	err := unix.PivotRoot(rootfs, oldrootfs)
	util.Must(err)
	util.Must(unix.Chdir("/"))
	util.Must(unix.Unmount("/oldrootfs", syscall.MNT_DETACH))
	util.Must(os.Remove("/oldrootfs"))
}