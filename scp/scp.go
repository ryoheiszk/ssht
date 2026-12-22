package scp

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"ssht/proc"
)

// [[SPEC-7]]

const (
	Running = "転送中"
	Done    = "完了"
	Failed  = "失敗"
	Stopped = "中止"
)

type Job struct {
	ID     int
	Host   string
	Up     bool
	Remote string
	Local  string
	State  string
	Bytes  int64
	Total  int64
	Err    string
}

func (j Job) Target() string {
	if j.Up {
		return j.Remote
	}
	return j.Local
}

func (j Job) Percent() float64 {
	if j.State == Done {
		return 1
	}
	if j.Total <= 0 {
		return -1
	}
	return min(float64(j.Bytes)/float64(j.Total), 1)
}

type job struct {
	Job
	end  func()
	stop bool
}

type Manager struct {
	Cmd     func(args []string) *exec.Cmd
	Run     func(host, cmd string) (string, error)
	Every   time.Duration
	changed func()
	mu      sync.Mutex
	next    int
	jobs    []*job
	wg      sync.WaitGroup
	closed  bool
}

func New(changed func()) *Manager {
	return &Manager{Cmd: command, Run: SSH, Every: 2 * time.Second, changed: changed}
}

func command(args []string) *exec.Cmd {
	c := exec.Command(proc.Bin("scp"), args...)
	proc.Hide(c)
	return c
}

func (m *Manager) Start(host, remote, local string, up bool) error {
	src, dir := remote, local
	if up {
		src, dir = local, remote
	}
	name := base(src)
	switch {
	case host == "":
		return errors.New("ホストを選んでください")
	case name == "" || name == "~" || name == ".":
		return errors.New("転送元のパスを入れてください")
	case dir == "":
		return errors.New("転送先のフォルダーを入れてください")
	}
	j := &job{Job: Job{Host: host, Up: up, Remote: src, Local: filepath.Join(dir, name), State: Running}}
	if up {
		j.Remote, j.Local = strings.TrimRight(dir, "/")+"/"+name, src
	}
	if err := m.add(j); err != nil {
		return err
	}
	if err := m.begin(j); err != nil {
		m.set(func() { m.jobs = slices.DeleteFunc(m.jobs, func(o *job) bool { return o == j }) })
		m.wg.Done()
		return err
	}
	return nil
}

func (m *Manager) add(j *job) error {
	m.mu.Lock()
	defer m.notify()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("終了中です")
	}
	for _, o := range m.jobs {
		if o.State == Running && o.Up == j.Up && same(o.Job, j.Job) {
			return fmt.Errorf("同じ転送先へ転送中です: %s", j.Target())
		}
	}
	m.next++
	j.ID = m.next
	m.jobs = append(m.jobs, j)
	m.wg.Add(1)
	return nil
}

func same(a, b Job) bool {
	if a.Up {
		return a.Host == b.Host && a.Target() == b.Target()
	}
	return strings.EqualFold(filepath.Clean(a.Target()), filepath.Clean(b.Target()))
}

func (m *Manager) stopped(j *job) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return j.stop
}

func (m *Manager) begin(j *job) error {
	found := false
	if j.Up {
		var err error
		if found, err = m.exists(j.Host, j.Remote); err != nil {
			return err
		}
	} else {
		_, err := os.Stat(j.Local)
		found = err == nil
	}
	if found {
		return fmt.Errorf("転送先に同名があります: %s", j.Target())
	}
	if m.stopped(j) {
		return errors.New("中止しました")
	}
	c := m.Cmd(Args(j.Host, j.Remote, j.Local, j.Up))
	msg := &bytes.Buffer{}
	c.Stderr = msg
	end, err := proc.Start(c)
	if err != nil {
		return err
	}
	m.set(func() { j.end = end })
	if m.stopped(j) {
		end()
	}
	go m.watch(j, c, msg)
	return nil
}
