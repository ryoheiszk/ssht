package gui

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"

	"ssht/scp"
)

// [[SPEC-7]]

type copier struct {
	m      *scp.Manager
	tree   *scp.Tree
	host   *ui.Signal[string]
	up     *ui.Signal[bool]
	remote *path
	local  *path
}

func (a *App) copier(m *scp.Manager) *copier {
	tree := scp.NewTree(func(host, cmd string) (string, error) { return m.Run(host, cmd) })
	c := &copier{m: m, tree: tree, host: ui.NewSignal(""), up: ui.NewSignal(false)}
	c.remote = a.path("~/", c.up.Get, func(dir string, hidden bool) func() ([]string, error) {
		host := c.host.Peek()
		return func() ([]string, error) { return tree.List(host, dir, hidden) }
	}, func(dir string) func() bool {
		host := c.host.Peek()
		return func() bool { return tree.Deep(host, dir) }
	})
	c.local = a.path(scp.Downloads(), func() bool { return !c.up.Get() }, func(dir string, _ bool) func() ([]string, error) {
		return func() ([]string, error) { return scp.Local(dir) }
	}, nil)
	return c
}

func (a *App) registered() []string {
	var out []string
	for _, t := range a.list.Get() {
		if !slices.Contains(out, t.Host) {
			out = append(out, t.Host)
		}
	}
	return out
}

func (a *App) copy() {
	c := a.scp
	host, remote, local, up := c.host.Peek(), c.remote.text.Peek(), c.local.text.Peek(), c.up.Peek()
	a.Async(func() error { return c.m.Start(host, remote, local, up) }, func(err error) {
		if a.tab.Peek() == 1 {
			a.sync(err)
		}
		a.Tick()
	})
}

func (a *App) act(fn func(int), id int) func() {
	return func() {
		fn(id)
		a.Tick()
	}
}

func (a *App) scpView() {
	c := a.scp
	ui.Watch(func() string {
		hs := a.registered()
		switch {
		case len(hs) == 0:
			return ""
		case slices.Contains(hs, c.host.Get()):
			return c.host.Get()
		}
		return hs[0]
	}, func(v, _ string) { c.host.Set(v) })
	ui.Watch(c.host.Get, func(_, _ string) { c.remote.reload() })
	ui.Column().Style(pane).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("ホスト")
			ui.Select(c.host, a.registered).Label("scp のホスト").Style(grow)
		})
		c.remote.View("リモートのパス", a.copy)
		ui.Row().Style(row).Children(func() {
			ui.Button(func() string {
				if c.up.Get() {
					return "↑ アップロード"
				}
				return "↓ ダウンロード"
			}).Label("転送の向き").OnClick(func() { c.up.Set(!c.up.Peek()) })
			ui.Spacer()
			ui.PrimaryButton("転送").OnClick(a.copy)
		})
		c.local.View("ローカルのパス", a.copy)
		ui.Divider()
		ui.ScrollView().Style(list).Children(func() {
			ui.For(a.jobs, func(j scp.Job) string { return strconv.Itoa(j.ID) }, a.job)
		})
	})
}

func (a *App) jobs() []scp.Job {
	a.tick.Get()
	return a.scp.m.List()
}

func (a *App) find(id int) scp.Job {
	for _, j := range a.jobs() {
		if j.ID == id {
			return j
		}
	}
	return scp.Job{}
}

func (a *App) job(j scp.Job) {
	name := "↓ " + j.Host + ":" + j.Remote
	if j.Up {
		name = "↑ " + j.Local + " → " + j.Host + ":" + j.Remote
	}
	cur := func() scp.Job { return a.find(j.ID) }
	running := func() bool { return cur().State == scp.Running }
	ui.Column().Style(pane).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text(name).Style(grow)
			ui.Show(running, func() {
				ui.Button("中止").Label(name + " を中止").OnClick(a.act(a.scp.m.Stop, j.ID))
			})
			ui.Show(func() bool { return !running() }, func() {
				ui.Button("消す").Label(name + " を消す").OnClick(a.act(a.scp.m.Remove, j.ID))
			})
		})
		ui.ProgressBar(func() float64 {
			if s := cur().State; s == scp.Failed || s == scp.Stopped {
				return 0
			}
			return cur().Percent()
		})
		ui.Text(func() string { return progress(cur()) }).Style(muted)
		ui.Show(func() bool { return cur().Err != "" }, func() {
			ui.Text(func() string { return cur().Err }).Style(fail)
		})
	})
}

func progress(j scp.Job) string {
	if p := j.Percent(); p >= 0 && j.Total > 0 {
		return fmt.Sprintf("%s %d%% %s / %s", j.State, int(p*100), size(j.Bytes), size(j.Total))
	}
	return fmt.Sprintf("%s %s", j.State, size(j.Bytes))
}

func size(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	f, i := float64(n)/unit, 0
	for f >= unit && i < 3 {
		f /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", f, []string{"KB", "MB", "GB", "TB"}[i])
}
