package tests

import (
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"ssht/tunnel"
)

// [[SPEC-2]]

func TestArgs(t *testing.T) {
	got := strings.Join(tunnel.Args("d00", 8766), " ")
	for _, want := range []string{"-N", "BatchMode=yes", "ExitOnForwardFailure=yes", "ServerAliveInterval=", "-L 8766:127.0.0.1:8766"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q に %q が無い", got, want)
		}
	}
	if !strings.HasSuffix(got, " d00") {
		t.Errorf("host が末尾に無い: %q", got)
	}
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("PT_HELPER") == "" {
		return
	}
	if os.Getenv("PT_HELPER") == "sleep" {
		time.Sleep(time.Minute)
	}
	os.Exit(1)
}

type spawns struct {
	mu   sync.Mutex
	cmds []*exec.Cmd
}

func (s *spawns) cmd(mode string) func(string, int) *exec.Cmd {
	return func(string, int) *exec.Cmd {
		c := exec.Command(os.Args[0], "-test.run=TestHelperProcess")
		c.Env = append(os.Environ(), "PT_HELPER="+mode)
		s.mu.Lock()
		s.cmds = append(s.cmds, c)
		s.mu.Unlock()
		return c
	}
}

func (s *spawns) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.cmds)
}

func (s *spawns) exited() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.cmds {
		if c.Process == nil {
			continue
		}
		p, err := os.FindProcess(c.Process.Pid)
		if err == nil && alive(p) {
			return false
		}
	}
	return true
}

func wait(f func() bool) bool {
	for i := 0; i < 100; i++ {
		if f() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func TestRestart(t *testing.T) {
	s := &spawns{}
	m := tunnel.New(s.cmd("exit"), 50*time.Millisecond, func() {})
	m.Start("h", 1)
	if !wait(func() bool { return s.count() >= 3 }) {
		t.Fatalf("再起動していない: %d", s.count())
	}
	m.Stop("h", 1)
	time.Sleep(200 * time.Millisecond)
	before := s.count()
	time.Sleep(300 * time.Millisecond)
	if s.count() != before {
		t.Fatal("Stop 後も再起動した")
	}
}

func TestStopAll(t *testing.T) {
	s := &spawns{}
	m := tunnel.New(s.cmd("sleep"), 50*time.Millisecond, func() {})
	m.Start("a", 1)
	m.Start("b", 2)
	if !wait(func() bool { return m.Running("a", 1) && m.Running("b", 2) }) {
		t.Fatal("起動していない")
	}
	m.StopAll()
	if !wait(s.exited) {
		t.Fatal("プロセスが残っている")
	}
	time.Sleep(200 * time.Millisecond)
	if s.count() != 2 {
		t.Fatalf("StopAll 後に再起動した: %d", s.count())
	}
}

func TestUp(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if !tunnel.Up(port) {
		t.Fatal("待ち受け中を検知しない")
	}
	l.Close()
	if tunnel.Up(port) {
		t.Fatal("閉じた後も Up")
	}
}
