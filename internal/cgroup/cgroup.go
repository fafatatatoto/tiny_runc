package cgroup

import (
	"os"
	"path/filepath"
	"strconv"
	// "github.com/fafatatatoto/Container_from_scratch/internal/util"
)

func ControlGroup() {
	path := "/sys/fs/cgroup/container_fs"
	err := os.Mkdir(path, 0755)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}
	os.WriteFile(filepath.Join(path, "pids.max"), []byte("20"), 0644)
	os.WriteFile(filepath.Join(path, "memory.max"), []byte(strconv.Itoa(100 * 1024 * 1024)), 0644)
	os.WriteFile(filepath.Join(path, "cpu.max"), []byte("20000 100000"), 0644)
	os.WriteFile(filepath.Join(path, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0644)
}
