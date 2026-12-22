package tunnel

import (
	"fmt"
	"net"
	"os/exec"
	"sync"
	"time"

	"ssht/proc"
)

// [[SPEC-2]]

type key struct {
	host string
	port int
}

type run struct {
	stop chan struct{}
	end  func()
}

type Manager struct {
	mu      sync.Mutex
	cmd     func(string, int) *exec.Cmd
	retry   time.Duration
	changed func()
	runs    map[key]*run
}

func Args(host string, port int) []string {
	return []string{
		"-N",
		"-o", "BatchMode=yes",
		"-o", "ExitOnForwardFailure=yes",
		"-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=3",
		"-L", fmt.Sprintf("%d:127.0.0.1:%d", port, port),
		host,
	}
}

func SSH(host string, port int) *exec.Cmd {
	c := exec.Command(proc.Bin("ssh"), Args(host, port)...)
	proc.Hide(c)
	return c
}

func Up(port int) bool {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return true
	}
	l.Close()
	return false
}

func New(cmd func(string, int) *exec.Cmd, retry time.Duration, changed func()) *Manager {
	return &Manager{cmd: cmd, retry: retry, changed: changed, runs: map[key]*run{}}
}

func (m *Manager) Start(host string, port int) {
	k := key{host, port}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.runs[k] != nil {
		return
	}
	r := &run{stop: make(chan struct{})}
	m.runs[k] = r
	go m.loop(k, r)
}

func (m *Manager) loop(k key, r *run) {
	for {
		c := m.cmd(k.host, k.port)
		if end, err := proc.Start(c); err == nil {
			if !m.attach(r, end) {
				end()
			}
			c.Wait()
			m.attach(r, nil)
			end()
		}
		select {
		case <-r.stop:
			return
		case <-time.After(m.retry):
		}
	}
}

func (m *Manager) attach(r *run, end func()) bool {
	m.mu.Lock()
	select {
	case <-r.stop:
		m.mu.Unlock()
		return false
	default:
	}
	r.end = end
	m.mu.Unlock()
	m.changed()
	return true
}

func (m *Manager) Stop(host string, port int) {
	m.mu.Lock()
	m.stop(key{host, port})
	m.mu.Unlock()
	m.changed()
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	for k := range m.runs {
		m.stop(k)
	}
	m.mu.Unlock()
	m.changed()
}

func (m *Manager) stop(k key) {
	r := m.runs[k]
	if r == nil {
		return
	}
	close(r.stop)
	if r.end != nil {
		r.end()
	}
	delete(m.runs, k)
}

func (m *Manager) Running(host string, port int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.runs[key{host, port}]
	return r != nil && r.end != nil
}

func (m *Manager) Connected(host string, port int) bool {
	return m.Running(host, port) && Up(port)
}

func (m *Manager) Count() int {
	m.mu.Lock()
	keys := make([]key, 0, len(m.runs))
	for k := range m.runs {
		keys = append(keys, k)
	}
	m.mu.Unlock()
	n := 0
	for _, k := range keys {
		if m.Connected(k.host, k.port) {
			n++
		}
	}
	return n
}
