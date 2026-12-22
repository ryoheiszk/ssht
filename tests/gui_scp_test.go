package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"ssht/scp"
)

// [[SPEC-7]]

func (f *fixture) retype(label, s string) {
	f.t.Helper()
	f.must(f.tt.Focus(label))
	f.tt.Key(ui.Ctrl, ui.KeyA)
	f.tt.Type(s)
	f.tt.Frame()
}

func (f *fixture) value(label string) string {
	i, _ := f.tt.AccessNamed(label)
	return i.Value
}

func (f *fixture) press(keys ...ui.Key) {
	for _, k := range keys {
		f.tt.Key(0, k)
	}
	f.tt.Frame()
}

func TestGUIScroll(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	dir := t.TempDir() + string(filepath.Separator)
	for i := 1; i <= 6; i++ {
		os.Mkdir(filepath.Join(dir, fmt.Sprintf("f%d", i)), 0o755)
	}
	f.must(tt.Click("scp"))
	tt.Frame()
	f.retype("ローカルのパス", dir+"f")
	if !tt.HasText("  f1") || tt.HasText("  f5") || !tt.HasText("0 / 6") {
		t.Fatalf("候補の先頭が出ない: %q", tt.Texts())
	}
	f.press(ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown)
	if !tt.HasText("› f6") || tt.HasText("  f1") || !tt.HasText("6 / 6") {
		t.Fatalf("↓ でスクロールしない: %q", tt.Texts())
	}
	f.press(ui.KeyUp, ui.KeyUp, ui.KeyUp, ui.KeyUp, ui.KeyUp)
	if !tt.HasText("› f1") || tt.HasText("  f6") {
		t.Fatalf("↑ でスクロールしない: %q", tt.Texts())
	}
	f.press(ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyTab)
	if v := f.value("ローカルのパス"); v != dir+"f6"+string(filepath.Separator) {
		t.Fatalf("スクロールした先を確定しない: %q", v)
	}
}

func TestGUIScp(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	f.must(tt.Click("scp"))
	tt.Frame()
	if f.value("リモートのパス") != "~/" || f.value("ローカルのパス") != scp.Downloads() || f.value("scp のホスト") != "" {
		t.Fatalf("初期値が違う: %q %q %q", f.value("リモートのパス"), f.value("ローカルのパス"), f.value("scp のホスト"))
	}
	f.retype("scp のホスト", "zzz")
	f.press(ui.KeyEnter)
	if !tt.HasText(`ssh config に無いホスト: "zzz"`) {
		t.Fatalf("config に無いホストで始めた: %q", tt.Texts())
	}
	f.retype("scp のホスト", "D00 ")
	f.press(ui.KeyEnter)
	if tt.HasText("ssh config に無いホスト") || !tt.HasText("転送元のパスを入れてください") {
		t.Fatalf("ssh -L と同じにホストを読まない: %q", tt.Texts())
	}
	f.retype("scp のホスト", "d0")
	f.press(ui.KeyEnter)
	if v := f.value("scp のホスト"); v != "d00" || len(f.d.List()) != 0 {
		t.Fatalf("Enter で候補を確定せず転送を始めた: %q %+v", v, f.d.List())
	}
	f.retype("scp のホスト", "d0")
	f.press(ui.KeyTab)
	if v := f.value("scp のホスト"); v != "d00" || len(f.st.Tunnels) != 0 {
		t.Fatalf("トンネル無しで ssh config のホストを選べない: %q", v)
	}

	f.retype("リモートのパス", "~/d")
	if !tt.HasText("Docs/") || !tt.HasText("data.csv") || tt.HasText("notes.txt") {
		t.Fatalf("候補が出ない: %q", tt.Texts())
	}
	f.press(ui.KeyTab)
	if v := f.value("リモートのパス"); v != "~/Docs/" {
		t.Fatalf("Tab で一番上にならない: %q", v)
	}
	tt.Type("a")
	tt.Frame()
	if v := f.value("リモートのパス"); v != "~/Docs/a" || !tt.HasText("a.txt") {
		t.Fatalf("確定の後にカーソルが末尾に無い: %q", v)
	}
	f.retype("リモートのパス", "~/.")
	if !tt.HasText(".bashrc") || tt.HasText("Docs/") {
		t.Fatalf(". を打っても隠しファイルが出ない: %q", tt.Texts())
	}
	f.retype("リモートのパス", "~/d")
	f.press(ui.KeyDown, ui.KeyDown, ui.KeyDown, ui.KeyUp, ui.KeyTab)
	if v := f.value("リモートのパス"); v != "~/Docs/" {
		t.Fatalf("↑↓ で選んだ候補にならない: %q", v)
	}

	f.must(tt.Click("転送の向き"))
	tt.Frame()
	if !tt.HasText("↑ アップロード") {
		t.Fatalf("向きが変わらない: %q", tt.Texts())
	}
	f.must(tt.Click("転送の向き"))
	tt.Frame()

	dir := t.TempDir() + string(filepath.Separator)
	f.retype("ローカルのパス", dir)
	f.retype("リモートのパス", "~/ok")
	f.press(ui.KeyEnter)
	if !wait(func() bool {
		f.app.Tick()
		tt.Frame()
		return tt.HasText("↓ d00:~/ok") && tt.HasText("完了 100% 2.0 KB / 2.0 KB")
	}) {
		t.Fatalf("一覧に出ない: %q", tt.Texts())
	}
	if _, err := os.Stat(filepath.Join(dir, "ok")); err != nil {
		t.Fatal("ダウンロードされない")
	}
	f.press(ui.KeyEnter)
	if !wait(func() bool { f.app.Tick(); tt.Frame(); return tt.HasText("転送先に同名があります") }) {
		t.Fatalf("同名の文が出ない: %q", tt.Texts())
	}

	f.must(tt.Click("転送の向き"))
	f.retype("ローカルのパス", filepath.Join(dir, "ok"))
	f.retype("リモートのパス", "~/exists/")
	f.press(ui.KeyEnter)
	if !wait(func() bool {
		f.app.Tick()
		tt.Frame()
		return tt.HasText("転送先に同名があります: ~/exists/ok")
	}) {
		t.Fatalf("アップロードの同名の文が出ない: %q", tt.Texts())
	}
}
