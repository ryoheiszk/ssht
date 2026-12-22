package gui

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"

	"ssht/scp"
)

// [[SPEC-7]]

const shown = 4

type path struct {
	a       *App
	text    *ui.Signal[string]
	names   *ui.Signal[[]string]
	sel     *ui.Signal[int]
	focus   *ui.Signal[bool]
	err     *ui.Signal[string]
	in      *ui.TextInputElement
	list    func(dir string, hidden bool) func() ([]string, error)
	deep    func(dir string) func() bool
	folders func() bool
	dir     string
	hidden  bool
	gen     int
}

func (a *App) path(init string, folders func() bool, list func(string, bool) func() ([]string, error), deep func(string) func() bool) *path {
	return &path{
		a: a, list: list, deep: deep, folders: folders, dir: "\x00",
		text:  ui.NewSignal(init),
		names: ui.NewSignalFunc[[]string](nil, nil),
		sel:   ui.NewSignal(-1),
		focus: ui.NewSignal(false),
		err:   ui.NewSignal(""),
	}
}

func (p *path) reload() {
	p.gen++
	gen := p.gen
	text := p.text.Peek()
	dir, _ := scp.Split(text)
	hidden := scp.Hidden(text)
	if dir != p.dir || hidden != p.hidden {
		p.set(nil, "")
	}
	p.dir, p.hidden = dir, hidden
	var names []string
	work := p.list(dir, hidden)
	p.a.Async(func() (err error) {
		names, err = work()
		return err
	}, func(err error) {
		if gen != p.gen {
			return
		}
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		p.set(names, msg)
		if err == nil && p.deep != nil {
			p.dig(gen, p.deep(dir))
		}
	})
}

func (p *path) dig(gen int, work func() bool) {
	more := false
	p.a.Async(func() error {
		more = work()
		return nil
	}, func(error) {
		if more && gen == p.gen {
			p.reload()
		}
	})
}

func (p *path) set(names []string, err string) {
	p.names.Set(names)
	p.sel.Set(-1)
	p.err.Set(err)
}

func (p *path) shown() []string {
	all := scp.Match(p.text.Get(), p.names.Get(), p.folders())
	return all[:min(len(all), shown)]
}

func (p *path) key(k ui.TextKey) bool {
	s := p.shown()
	i := p.sel.Peek()
	switch {
	case k.Key == ui.KeyDown:
		p.sel.Set(min(i+1, len(s)-1))
	case k.Key == ui.KeyUp:
		p.sel.Set(max(i-1, -1))
	case k.Key == ui.KeyTab && k.Mods == 0 && len(s) > 0:
		p.in.ReplaceText(0, math.MaxInt, s[min(max(i, 0), len(s)-1)])
	default:
		return false
	}
	return true
}

func (p *path) View(label string, submit func()) {
	ui.Watch(p.text.Get, func(v, _ string) {
		p.sel.Set(-1)
		if dir, _ := scp.Split(v); dir != p.dir || scp.Hidden(v) != p.hidden {
			p.reload()
		}
	})
	p.in = ui.TextInput(p.text).Placeholder(label).OnSubmit(submit).OnTextKey(p.key)
	p.in.Label(label).OnFocus(func(on bool) {
		p.focus.Set(on)
		if on {
			p.reload()
		}
	})
	ui.Show(func() bool { return p.err.Get() != "" }, func() {
		ui.Text(p.err).Style(fail)
	})
	ui.Show(p.focus.Get, func() {
		ui.For(p.shown, func(s string) string { return s }, func(s string) {
			dir, _ := scp.Split(s[:len(s)-1])
			ui.Text(func() string {
				if slices.Index(p.shown(), s) == p.sel.Get() {
					return "› " + s[len(dir):]
				}
				return "  " + s[len(dir):]
			}).Style(muted)
		})
	})
}
