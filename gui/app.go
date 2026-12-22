package gui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"ssht/scp"
	"ssht/store"
	"ssht/tunnel"
)

// [[SPEC-6]]

type Login interface {
	Enabled() bool
	Enable() error
	Disable() error
}

type App struct {
	store   *store.Store
	tunnels *tunnel.Manager
	login   Login
	hosts   func() []string
	Hide    func()
	Quit    func()
	Async   func(work func() error, done func(error))
	list    *ui.Signal[[]store.Tunnel]
	known   *ui.Signal[[]string]
	host    *ui.Signal[string]
	port    *ui.Signal[string]
	msg     *ui.Signal[string]
	auto    *ui.Signal[bool]
	tick    *ui.Signal[int]
	tab     *ui.Signal[int]
	scp     *copier
}

func New(st *store.Store, t *tunnel.Manager, m *scp.Manager, login Login, hosts func() []string) *App {
	a := &App{
		store: st, tunnels: t, login: login, hosts: hosts,
		Hide: func() {}, Quit: func() {},
		Async: func(work func() error, done func(error)) { done(work()) },
		list:  ui.NewSignalFunc[[]store.Tunnel](nil, nil),
		known: ui.NewSignalFunc(hosts(), nil),
		host:  ui.NewSignal(""),
		port:  ui.NewSignal(""),
		msg:   ui.NewSignal(""),
		auto:  ui.NewSignal(login.Enabled()),
		tick:  ui.NewSignal(0),
		tab:   ui.NewSignal(0),
	}
	a.scp = a.copier(m)
	a.sync(nil)
	return a
}

// [[SPEC-3]]
func (a *App) Resume() {
	known := a.hosts()
	used := map[int]bool{}
	for _, t := range a.store.Tunnels {
		if t.On && !used[t.Port] && slices.Contains(known, t.Host) {
			used[t.Port] = true
			a.tunnels.Start(t.Host, t.Port)
		}
	}
}

func (a *App) Refresh() {
	a.known.Set(a.hosts())
	a.auto.Set(a.login.Enabled())
	a.scp.tree.Reset()
	a.Tick()
}

func (a *App) Tick() {
	a.tick.Update(func(n int) int { return n + 1 })
}

func (a *App) Fail(err error) {
	a.sync(err)
}

func (a *App) add() {
	host := strings.TrimSpace(a.host.Peek())
	if host == "" {
		a.sync(fmt.Errorf("ホストを選んでください"))
		return
	}
	i := slices.IndexFunc(a.known.Peek(), func(k string) bool { return strings.EqualFold(k, host) })
	if i < 0 {
		a.sync(fmt.Errorf("ssh config に無いホスト: %q", host))
		return
	}
	host = a.known.Peek()[i]
	port, err := store.Port(a.port.Peek())
	if err == nil {
		err = a.store.Add(host, port)
	}
	if err != nil {
		a.sync(err)
		return
	}
	a.host.Set("")
	a.port.Set("")
	a.toggle(host, port, true)
}

func (a *App) toggle(host string, port int, on bool) {
	offs, err := a.store.Set(host, port, on)
	if err != nil {
		a.sync(err)
		return
	}
	for _, t := range offs {
		a.tunnels.Stop(t.Host, t.Port)
	}
	if on {
		a.tunnels.Start(host, port)
	} else {
		a.tunnels.Stop(host, port)
	}
	a.sync(nil)
}

func (a *App) remove(host string, port int) {
	err := a.store.Remove(host, port)
	if err == nil {
		a.tunnels.Stop(host, port)
	}
	a.sync(err)
}

// [[SPEC-4]]
func (a *App) setLogin(on bool) {
	if on == a.login.Enabled() {
		return
	}
	apply := a.login.Disable
	if on {
		apply = a.login.Enable
	}
	a.Async(apply, func(err error) {
		a.auto.Set(a.login.Enabled())
		a.sync(err)
	})
}

func (a *App) sync(err error) {
	a.list.Set(slices.Clone(a.store.Tunnels))
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	a.msg.Set(msg)
}

func (a *App) status(t store.Tunnel) string {
	a.tick.Get()
	switch {
	case !t.On:
		return "停止"
	case a.tunnels.Connected(t.Host, t.Port):
		return "接続中"
	}
	return "接続待ち"
}
