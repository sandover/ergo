package main

import (
	"os"
	"syscall"
)

func peakRSS(state *os.ProcessState) *int64 {
	usage, ok := state.SysUsage().(*syscall.Rusage)
	if !ok {
		return nil
	}
	bytes := usage.Maxrss * 1024
	return &bytes
}
