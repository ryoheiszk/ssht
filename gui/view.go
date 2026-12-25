package gui

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"ssht/store"
)

// [[SPEC-6]]

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(10))
	pane  = s.Of(s.Width(s.Fill), s.Grow(1), s.Gap(6))
	row   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	grow  = s.Of(s.Grow(1))
	list  = s.Of(s.Grow(1), s.Height(0), s.Gap(6))
	title = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	muted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	fail  = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	port  = s.Of(s.Width(80))
)

func (a *App) View() {
	ui.Shortcut(0, ui.KeyEscape, func() { a.Hide() })
	ui.Column().Style(page).Children(func() {
		ui.Row().Style(row).Children(func() {
			ui.Text("ssht").Style(title)
			ui.Tabs(a.tab, "ssh -L", "scp")
		})
		ui.Watch(a.tab.Get, func(v, prev int) {
			if v != prev {
				a.msg.Set("")
			}
		})
		ui.TabPanels(a.tab, a.tunnelView, a.scpView)
		ui.Show(func() bool { return a.msg.Get() != "" }, func() {
			ui.Text(a.msg).Style(fail)
		})
		ui.Divider()
		ui.Row().Style(row).Children(func() {
			ui.Switch(a.auto, "ログイン時に起動")
			ui.Watch(a.auto.Get, func(v, _ bool) { a.setLogin(v) })
			ui.Spacer()
			ui.Button("終了").OnClick(func() { a.Quit() })
		})
	})
}

func (a *App) tunnelView() {
	ui.Column().Style(pane).Children(func() {
		ui.ScrollView().Style(list).Children(func() {
			ui.Show(func() bool { return len(a.list.Get()) == 0 }, func() {
				ui.Text("トンネルはまだありません").Style(muted)
			})
			ui.For(a.list, key, a.row)
		})
		ui.Divider()
		ui.TextInput(a.name).Placeholder("ニックネーム（任意）").OnSubmit(a.submit).Label("ニックネーム")
		ui.Row().Style(row).Children(func() {
			a.hostField(a.host, "ホスト", a.submit)
			ui.TextInput(a.port).Placeholder("ポート").OnSubmit(a.submit).Label("ポート").Style(port)
			editing := func() bool { return a.editing.Get() != nil }
			ui.Show(editing, func() { ui.Button("取消").OnClick(a.cancel) })
			ui.PrimaryButton(func() string {
				if editing() {
					return "適用"
				}
				return "追加"
			}).OnClick(a.submit)
		})
	})
}

func key(t store.Tunnel) string {
	return fmt.Sprintf("%s:%d:%v:%s", t.Host, t.Port, t.On, t.Name)
}

// [[SPEC-6]]
func (a *App) detail(t store.Tunnel) string {
	if t.Name == "" {
		return a.status(t)
	}
	return a.status(t) + "・" + t.Name
}

func (a *App) row(t store.Tunnel) {
	name := t.Host + ":" + strconv.Itoa(t.Port)
	on := ui.NewSignal(t.On)
	ui.Watch(on.Get, func(v, _ bool) {
		if v != t.On {
			a.toggle(t.Host, t.Port, v)
		}
	})
	ui.Row().Style(row).Children(func() {
		ui.Column().Style(grow).Children(func() {
			ui.Text(name)
			ui.Text(func() string { return a.detail(t) }).Style(muted)
		})
		ui.Show(func() bool { return a.status(t) == "接続中" }, func() {
			url := fmt.Sprintf("http://localhost:%d", t.Port)
			ui.Link("↗", url).Label(name + " をブラウザーで開く").Tooltip(url)
		})
		ui.Switch(on, "").Label(name + " の接続")
		iconButton(pencil, name+" を編集", func() { a.edit(t) })
		iconButton(trash, name+" を削除", func() { a.remove(t.Host, t.Port) })
	})
}
