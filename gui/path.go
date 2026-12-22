package gui

import (
	"fmt"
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
	top     *ui.Signal[int]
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
		top:   ui.NewSignal(0),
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
	prev := ""
	if all, i := p.all(), p.sel.Peek(); i >= 0 && i < len(all) {
		prev = all[i]
	}
	p.names.Set(names)
	p.pick(slices.Index(p.all(), prev))
	p.err.Set(err)
}

func (p *path) pick(i int) {
	p.sel.Set(i)
	top := p.top.Peek()
	switch {
	case i < top:
		top = max(i, 0)
	case i >= top+shown:
		top = i - shown + 1
	}
	p.top.Set(top)
}

func (p *path) all() []string {
	return scp.Match(p.text.Get(), p.names.Get(), p.folders())
}

func (p *path) shown() []string {
	all := p.all()
	top := min(p.top.Get(), max(len(all)-shown, 0))
	return all[top:min(len(all), top+shown)]
}

func (p *path) key(k ui.TextKey) bool {
	all := p.all()
	i := min(p.sel.Peek(), len(all)-1)
	switch {
	case k.Key == ui.KeyDown:
		p.pick(min(i+1, len(all)-1))
	case k.Key == ui.KeyUp:
		p.pick(max(i-1, -1))
	case k.Key == ui.KeyTab && k.Mods == 0 && len(all) > 0:
		p.in.ReplaceText(0, math.MaxInt, all[max(i, 0)])
	default:
		return false
	}
	return true
}

func (p *path) count() string {
	n := len(p.all())
	if n <= shown {
		return ""
	}
	return fmt.Sprintf("%d / %d", p.sel.Get()+1, n)
}

func (p *path) View(label string, submit func()) {
	ui.Watch(p.text.Get, func(v, _ string) {
		p.pick(-1)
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
				if slices.Index(p.all(), s) == p.sel.Get() {
					return "› " + s[len(dir):]
				}
				return "  " + s[len(dir):]
			}).Style(muted)
		})
		ui.Show(func() bool { return p.count() != "" }, func() {
			ui.Text(p.count).Style(muted)
		})
	})
}
