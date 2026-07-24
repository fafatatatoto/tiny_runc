package security

import (
	"golang.org/x/sys/unix"
	"github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func DropCaps() {
	caps := []uintptr {
		unix.CAP_SYS_ADMIN, unix.CAP_SYS_MODULE, 
	}
	for _, cap := range caps {
		util.Must(unix.Prctl(unix.PR_CAPBSET_DROP, cap, 0 ,0, 0));
	}
}