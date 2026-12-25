package tests

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"ssht/gui"
	"ssht/scp"
	"ssht/store"
	"ssht/tunnel"
)

// [[SPEC-6]]

type fakeLogin struct{ on bool }

func (f *fakeLogin) Enabled() bool  { return f.on }
func (f *fakeLogin) Enable() error  { f.on = true; return nil }
func (f *fakeLogin) Disable() error { f.on = false; return nil }

type fixture struct {
	t     *testing.T
	path  string
	st    *store.Store
	sp    *spawns
	m     *tunnel.Manager
	d     *scp.Manager
	login *fakeLogin
	quit  int
	tt    *ui.Tester
	app   *gui.App
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{t: t, path: filepath.Join(t.TempDir(), "tunnels.json"), login: &fakeLogin{}}
	f.st, _ = store.Load(f.path)
	f.sp = &spawns{}
	f.m = tunnel.New(f.sp.cmd("sleep"), time.Hour, func() {})
	t.Cleanup(f.m.StopAll)
	f.d, _ = fakeScp(t)
	a := gui.New(f.st, f.m, f.d, f.login, func() []string { return []string{"d00", "p01", "d00-old"} })
	a.Quit = func() { f.quit++ }
	f.app = a
	f.tt = ui.NewTester(a.View, 420, 540)
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) add(host, port string) {
	f.t.Helper()
	f.must(f.tt.Focus("ホスト"))
	f.tt.Type(host)
	f.must(f.tt.Focus("ポート"))
	f.tt.Type(port)
	f.tt.Key(0, ui.KeyEnter)
	f.tt.Frame()
}

func TestGUIRejects(t *testing.T) {
	for _, c := range []struct{ host, port, msg string }{
		{"zzz", "8766", `ssh config に無いホスト: "zzz"`},
		{"d00", "abc", `ポートは 1〜65535 の整数: "abc"`},
	} {
		f := newFixture(t)
		f.add(c.host, c.port)
		if !f.tt.HasText(c.msg) || len(f.st.Tunnels) != 0 {
			t.Errorf("%+v: %v", c, f.tt.Texts())
		}
	}
}

func TestGUIHidesHosts(t *testing.T) {
	f := newFixture(t)
	f.must(f.tt.Click("ホスト"))
	f.tt.Frame()
	if f.tt.HasText("p01") {
		t.Fatalf("入力前に全ホストを出した: %v", f.tt.Texts())
	}
}

func TestGUI(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	f.add("D00", "8766")
	want := []store.Tunnel{{Host: "d00", Port: 8766, On: true}}
	saved, _ := store.Load(f.path)
	if !reflect.DeepEqual(f.st.Tunnels, want) || !reflect.DeepEqual(saved.Tunnels, want) {
		t.Fatalf("追加されない: %+v %+v %v", f.st.Tunnels, saved.Tunnels, tt.Texts())
	}
	if !tt.HasText("d00:8766") || !tt.Checked("d00:8766 の接続") || !wait(func() bool { return f.m.Running("d00", 8766) }) {
		t.Fatalf("一覧に ON で出ない: %v", tt.Texts())
	}

	f.must(tt.Click("d00:8766 の接続"))
	tt.Frame()
	if f.st.Tunnels[0].On || tt.Checked("d00:8766 の接続") || !wait(func() bool { return !f.m.Running("d00", 8766) }) {
		t.Fatal("OFF にならない")
	}

	f.must(tt.Click("d00:8766 を削除"))
	tt.Frame()
	if len(f.st.Tunnels) != 0 || tt.HasText("d00:8766") {
		t.Fatalf("削除されない: %v", tt.Texts())
	}

	for _, on := range []bool{true, false} {
		f.must(tt.Click("ログイン時に起動"))
		tt.Frame()
		if f.login.on != on {
			t.Fatalf("ログイン時に起動が %v にならない", on)
		}
	}

	f.add("d00", "8766")
	f.add("zzz", "1")
	f.must(tt.Click("scp"))
	tt.Frame()
	if !tt.HasText("リモートのパス") || tt.HasText("d00:8766") || tt.HasText("ssh config に無いホスト") {
		t.Fatalf("scp のタブに切り替わらないか、エラー文が残る: %v", tt.Texts())
	}
	f.must(tt.Click("ssh -L"))
	tt.Frame()
	if !tt.HasText("d00:8766") || !tt.Checked("d00:8766 の接続") {
		t.Fatalf("ssh -L のタブに戻ると一覧が違う: %v", tt.Texts())
	}

	f.must(tt.Click("終了"))
	if f.quit != 1 {
		t.Fatal("終了されない")
	}
}
