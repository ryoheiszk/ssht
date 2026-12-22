package scp

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"ssht/proc"
)

// [[SPEC-7]]

var opts = []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3"}

func home() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Downloads") + string(filepath.Separator)
}

func SSHArgs(host, cmd string) []string {
	return append(append([]string{}, opts...), host, cmd)
}

func Args(host, remote, local string, up bool) []string {
	a := append([]string{"-r"}, opts...)
	if up {
		return append(a, local, host+":"+remote)
	}
	return append(a, host+":"+remote, local)
}

func SSH(host, cmd string) (string, error) {
	c := exec.Command(proc.Bin("ssh"), SSHArgs(host, cmd)...)
	proc.Hide(c)
	var out, msg bytes.Buffer
	c.Stdout, c.Stderr = &out, &msg
	end, err := proc.Start(c)
	if err != nil {
		return "", err
	}
	defer end()
	if err := c.Wait(); err != nil {
		return "", fail(err, msg.String())
	}
	return out.String(), nil
}

func (m *Manager) Ls(host, dir string) ([]string, error) {
	if host == "" || dir == "" {
		return nil, nil
	}
	out, err := m.Run(host, "ls -1Ap -- "+Quote(dir))
	return lines(out), err
}

func (m *Manager) size(host, p string) int64 {
	q := Quote(p)
	out, err := m.Run(host, "du -sb -- "+q+" 2>/dev/null || du -sk -- "+q+" | awk '{print $1*1024}'")
	f := strings.Fields(out)
	if err != nil || len(f) == 0 {
		return 0
	}
	n, _ := strconv.ParseInt(f[0], 10, 64)
	return n
}

func (m *Manager) exists(host, p string) (bool, error) {
	q := Quote(p)
	out, err := m.Run(host, "if test -e "+q+" || test -L "+q+"; then echo y; else echo n; fi")
	if err != nil {
		return false, err
	}
	switch l := lines(out); {
	case len(l) > 0 && l[len(l)-1] == "n":
		return false, nil
	case len(l) > 0 && l[len(l)-1] == "y":
		return true, nil
	}
	return false, errors.New("転送先を確かめられません")
}

func fail(err error, msg string) error {
	lines := strings.Split(strings.TrimSpace(msg), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return errors.New(last)
	}
	return err
}
