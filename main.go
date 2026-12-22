package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"ssht/autostart"
	"ssht/gui"
	"ssht/hosts"
	"ssht/icon"
	"ssht/scp"
	"ssht/store"
	"ssht/tunnel"
)

// [[SPEC-4]] [[SPEC-8]]

const title = "ssht"

type app struct {
	gui     *gui.App
	tunnels *tunnel.Manager
	win     *mygo.Window
	tray    *mygo.Tray
	hidden  time.Time
}

func main() {
	mygo.App.SetName(title)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {})
	a := &app{}
	a.tunnels = tunnel.New(tunnel.SSH, 5*time.Second, a.refresh)
	s, err := store.Load(store.Path())
	exe, _ := os.Executable()
	copies := scp.New(func() { a.win.Update(a.gui.Tick) })
	login := autostart.New(autostart.Dir(), exe)
	mygo.Use(updater.Plugin)
	a.gui = gui.New(s, a.tunnels, copies, login, hosts.Load)
	if err == nil && autostart.Installed(exe) {
		err = login.Repoint()
	}
	if err != nil {
		a.gui.Fail(err)
	}
	mygo.App.OnSecondInstance(func([]string, string) { a.show() })
	mygo.App.OnQuit(func() {
		a.tunnels.StopAll()
		copies.StopAll()
	})
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *app) ready() {
	var err error
	a.tray, err = mygo.NewTray(mygo.TrayOptions{ID: title, Icon: icon.Get(false), ToolTip: title})
	if err != nil {
		log.Fatal("tray: ", err)
	}
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             title,
		Width:             420,
		Height:            540,
		Hidden:            true,
		Frameless:         true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Content:           ui.View(a.gui.View),
	})
	a.gui.Hide = a.hide
	a.gui.Quit = mygo.App.Quit
	a.gui.Async = func(work func() error, done func(error)) {
		go func() {
			err := work()
			a.win.Update(func() { done(err) })
		}()
	}
	a.win.OnBlur(a.hide)
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			a.hide()
		}
	})
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "開く", Click: func(*mygo.MenuItem, *mygo.Window) { a.show() }},
		{Label: "更新を確認", Click: func(*mygo.MenuItem, *mygo.Window) { updater.CheckForUpdates() }},
		mygo.Separator(),
		{Label: "終了", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	a.tray.OnClick(a.toggle)
	a.tray.OnRightClick(func() {
		a.hide()
		a.tray.SetMenu(menu)
		defer a.tray.SetMenu(nil)
		a.tray.PopUpMenu()
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { a.tray.Destroy() })
	a.gui.Resume()
	if !slices.Contains(os.Args[1:], autostart.Flag) {
		a.show()
	}
	go func() {
		for range time.Tick(2 * time.Second) {
			a.refresh()
		}
	}()
}

// [[SPEC-5]]
func (a *app) refresh() {
	n := a.tunnels.Count()
	a.tray.SetIcon(icon.Get(n > 0), false)
	a.tray.SetToolTip(fmt.Sprintf("%s: %d 接続中", title, n))
	a.win.Update(a.gui.Tick)
}

func (a *app) hide() {
	a.hidden = time.Now()
	a.win.Hide()
}

func (a *app) toggle() {
	if a.win.IsVisible() {
		a.hide()
		return
	}
	if time.Since(a.hidden) > 300*time.Millisecond {
		a.show()
	}
}
