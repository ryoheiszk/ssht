package scp

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

// [[SPEC-7]]

func (m *Manager) watch(j *job, c *exec.Cmd, msg *bytes.Buffer) {
	defer m.wg.Done()
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	go func() {
		t := m.measure(j, true)
		m.set(func() {
			if j.State == Running {
				j.Total = t
			}
		})
	}()
	tick := time.NewTicker(m.Every)
	defer tick.Stop()
	got := make(chan int64, 1)
	busy := false
	for {
		select {
		case err := <-done:
			j.end()
			m.finish(j, err, msg.String())
			return
		case n := <-got:
			busy = false
			m.set(func() {
				if j.State == Running {
					j.Bytes = n
				}
			})
		case <-tick.C:
			if !busy {
				busy = true
				go func() { got <- m.measure(j, false) }()
			}
		}
	}
}

func (m *Manager) set(fn func()) {
	m.mu.Lock()
	fn()
	m.mu.Unlock()
	m.notify()
}

func (m *Manager) notify() {
	m.mu.Lock()
	closed := m.closed
	m.mu.Unlock()
	if !closed {
		m.changed()
	}
}

func (m *Manager) measure(j *job, total bool) int64 {
	if j.Up == total {
		return usage(j.Local)
	}
	return m.size(j.Host, j.Remote)
}

func (m *Manager) finish(j *job, err error, msg string) {
	stop := m.stopped(j)
	state, text := Done, ""
	switch {
	case err == nil:
	case stop:
		state = Stopped
		m.clean(j)
	default:
		state, text = Failed, fail(err, msg).Error()
	}
	n := int64(0)
	if state == Done {
		n = m.measure(j, false)
	}
	m.set(func() {
		j.State, j.Err = state, text
		if state == Done {
			j.Bytes = max(j.Total, n)
			j.Total = j.Bytes
		}
	})
}

func (m *Manager) clean(j *job) {
	if j.Up {
		m.Run(j.Host, "rm -rf -- "+Quote(j.Remote))
		return
	}
	os.RemoveAll(j.Local)
}

func (m *Manager) List() []Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Job, len(m.jobs))
	for i, j := range m.jobs {
		out[i] = j.Job
	}
	return out
}

func (m *Manager) Stop(id int) {
	m.mu.Lock()
	var end func()
	for _, j := range m.jobs {
		if j.ID == id && j.State == Running {
			j.stop, end = true, j.end
		}
	}
	m.mu.Unlock()
	if end != nil {
		end()
	}
}

func (m *Manager) StopAll() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	for _, j := range m.List() {
		m.Stop(j.ID)
	}
	m.wg.Wait()
}

func (m *Manager) Remove(id int) {
	m.set(func() {
		m.jobs = slices.DeleteFunc(m.jobs, func(j *job) bool { return j.ID == id && j.State != Running })
	})
}

func usage(p string) int64 {
	var n int64
	filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}
