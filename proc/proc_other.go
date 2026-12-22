//go:build !windows

package proc

import (
	"os/exec"
	"sync"
)

func Hide(c *exec.Cmd) {}

func Bin(name string) string { return name }

func Start(c *exec.Cmd) (func(), error) {
	if err := c.Start(); err != nil {
		return nil, err
	}
	var once sync.Once
	return func() { once.Do(func() { c.Process.Kill() }) }, nil
}
