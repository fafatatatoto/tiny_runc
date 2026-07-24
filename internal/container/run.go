package container

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"golang.org/x/sys/unix"
	"github.com/fafatatatoto/Container_from_scratch/internal/util"
	"github.com/fafatatatoto/Container_from_scratch/internal/filesystem"
	"github.com/fafatatatoto/Container_from_scratch/internal/cgroup"
	"github.com/fafatatatoto/Container_from_scratch/internal/namespace"
	"github.com/fafatatatoto/Container_from_scratch/internal/network"
	"github.com/fafatatatoto/Container_from_scratch/internal/security"
)

func Run() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = namespace.SysProcAttr()
	
	pipeRead, pipeWrite, err := os.Pipe();
	util.Must(err)
	cmd.ExtraFiles = []*os.File{pipeRead}
	util.Must(cmd.Start());
	pipeRead.Close()
	network.SetHost(cmd.Process.Pid, pipeWrite);
	err = cmd.Wait()
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "wait: %v\n", err)
		os.Exit(1)
	}

}

func Child() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())
	
	pipeRead := os.NewFile(3, "reader")
	defer pipeRead.Close()

	nameBytes, err := io.ReadAll(pipeRead)
	util.Must(err)
	peerName := strings.TrimSpace(string(nameBytes))
	if peerName == "" {panic("peer has no name")}
	
	network.SetChild(peerName)
	cgroup.ControlGroup()
	util.Must(namespace.SetHostName("container"))
	util.Must(unix.Mount("", "/", "", syscall.MS_REC | syscall.MS_PRIVATE, "",))
	filesystem.PivotRoot()
	util.Must(os.WriteFile("/etc/resolv.conf", []byte("nameserver 8.8.8.8\n"), 0644))
	util.Must(unix.Mount("proc", "/proc", "proc", 0, "",))
	util.Must(unix.Mount("devpts", "/dev/pts", "devpts", 0, "",))
	security.DropCaps()
	util.Must(syscall.Exec(os.Args[2], os.Args[2:], os.Environ()))

	util.Must(syscall.Unmount("/proc", 0))
	util.Must(syscall.Unmount("/dev/pts", 0))
}
