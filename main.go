package main

import (
	"os"
	"fmt"
	"github.com/fafatatatoto/Container_from_scratch/internal/container"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: container run <cmd> ...")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "run":
		container.Run()
	case "child":
		container.Child()
	default:
		panic("unknown command")
	}
}



