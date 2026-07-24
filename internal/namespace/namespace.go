package namespace

import (
	// "github.com/fafatatatoto/Container_from_scratch/internal/util"
	"syscall"
)

func cloneFlags() uintptr {
	return syscall.CLONE_NEWUTS | 
	syscall.CLONE_NEWPID | 
	syscall.CLONE_NEWNS |
	syscall.CLONE_NEWNET
	// syscall.CLONE_NEWUSER
}

func SysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Cloneflags: cloneFlags(),
		// UidMappings: []syscall.SysProcIDMap{
		// 	{ContainerID: 0, HostID: os.Getuid(), Size: 1},
		// },
		// GidMappings: []syscall.SysProcIDMap{
		// 	{ContainerID: 0, HostID: os.Getgid(), Size: 1},
		// },
		// GidMappingsEnableSetgroups: false,
	}
}

func SetHostName(name string) error {
	return syscall.Sethostname([]byte(name))
}