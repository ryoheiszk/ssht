//go:build !windows

package tests

import (
	"os"
	"syscall"
)

// [[SPEC-2]]

func alive(p *os.Process) bool {
	return p.Signal(syscall.Signal(0)) == nil
}
