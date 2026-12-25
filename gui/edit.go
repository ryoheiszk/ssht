package gui

import (
	_ "embed"
	"strconv"

	"github.com/egoist/mygo/ui"

	"ssht/store"
)

// [[SPEC-6]]

var (
	//go:embed pencil.svg
	pencilSVG []byte
	//go:embed trash.svg
	trashSVG []byte
	pencil   = mustSVG(pencilSVG)
	trash    = mustSVG(trashSVG)
)

func mustSVG(b []byte) *ui.SVG {
	s, err := ui.ParseSVG(b)
	if err != nil {
		panic(err)
	}
	return s
}

func iconButton(svg *ui.SVG, label string, click func()) {
	ui.Button("").Children(func() { ui.Icon(svg) }).Label(label).Tooltip(label).OnClick(click)
}

func (a *App) edit(t store.Tunnel) {
	a.editing.Set(&t)
	a.host.Set(t.Host)
	a.port.Set(strconv.Itoa(t.Port))
	a.name.Set(t.Name)
	a.msg.Set("")
}

func (a *App) cancel() {
	a.editing.Set(nil)
	a.host.Set("")
	a.port.Set("")
	a.name.Set("")
}

// [[SPEC-3]]
func (a *App) submit() {
	host, err := a.resolve(a.host.Peek())
	if err != nil {
		a.sync(err)
		return
	}
	port, err := store.Port(a.port.Peek())
	if err != nil {
		a.sync(err)
		return
	}
	e := a.editing.Peek()
	if e == nil {
		if err := a.store.Add(host, port, a.name.Peek()); err != nil {
			a.sync(err)
			return
		}
		a.cancel()
		a.toggle(host, port, true)
		return
	}
	prev, err := a.store.Edit(e.Host, e.Port, host, port, a.name.Peek())
	if err != nil {
		a.sync(err)
		return
	}
	a.cancel()
	if prev.On && (prev.Host != host || prev.Port != port) {
		a.tunnels.Stop(prev.Host, prev.Port)
		a.toggle(host, port, true)
		return
	}
	a.sync(nil)
}
