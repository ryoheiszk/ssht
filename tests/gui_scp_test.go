package tests

import (
	"os"
	"path/filepath"
	"slices"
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

func TestGUIScp(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	f.add("d00", "8766")
	f.add("d00", "8767")
	f.add("p01", "9000")
	f.must(tt.Click("scp"))
	tt.Frame()
	if f.value("リモートのパス") != "~/" || f.value("ローカルのパス") != scp.Downloads() {
		t.Fatalf("初期値が違う: %q %q", f.value("リモートのパス"), f.value("ローカルのパス"))
	}
	f.must(tt.Click("scp のホスト"))
	tt.Frame()
	var opts []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem {
			opts = append(opts, a.Name)
		}
	}
	if !slices.Equal(opts, []string{"d00", "p01"}) {
		t.Fatalf("ホストの候補が違う: %q", opts)
	}
	f.press(ui.KeyEscape)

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
