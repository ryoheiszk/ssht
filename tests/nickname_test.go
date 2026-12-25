package tests

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"ssht/store"
)

// [[SPEC-3]] [[SPEC-6]]

func TestNickname(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tunnels.json")
	if err := os.WriteFile(path, []byte(`[{"host":"a","port":1,"on":true}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, err := store.Load(path)
	if err != nil || !reflect.DeepEqual(st.Tunnels, []store.Tunnel{{Host: "a", Port: 1, On: true}}) {
		t.Fatalf("ニックネームの無い JSON を読めない: %+v %v", st.Tunnels, err)
	}
	same := func(want ...store.Tunnel) {
		t.Helper()
		r, err := store.Load(path)
		if err != nil || !reflect.DeepEqual(r.Tunnels, want) {
			t.Fatalf("got %+v want %+v %v", r.Tunnels, want, err)
		}
	}
	if err := st.Add("b", 2, " 管理画面 "); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Edit("a", 1, "a", 1, " 管理画面 "); err != nil {
		t.Fatalf("同じニックネームを許さない: %v", err)
	}
	same(store.Tunnel{Host: "a", Port: 1, Name: "管理画面", On: true}, store.Tunnel{Host: "b", Port: 2, Name: "管理画面"})
	if _, err := st.Edit("b", 2, "b", 2, " "); err != nil {
		t.Fatal(err)
	}
	same(store.Tunnel{Host: "a", Port: 1, Name: "管理画面", On: true}, store.Tunnel{Host: "b", Port: 2})
}

func TestGUINickname(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	rename := func(from, to string) {
		t.Helper()
		f.must(tt.Click("d00:8766 を編集"))
		tt.Frame()
		if v := value(tt, "ニックネーム"); v != from {
			t.Fatalf("編集で欄に入らない: %q", v)
		}
		f.must(tt.Focus("ニックネーム"))
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Type(to)
		f.must(tt.Click("適用"))
		tt.Frame()
	}
	f.must(tt.Focus("ニックネーム"))
	tt.Type("管理画面")
	f.add("d00", "8766")
	if !tt.HasExactText("d00:8766") || !tt.HasExactText("接続待ち・管理画面") || value(tt, "ニックネーム") != "" {
		t.Fatalf("ニックネームが出ない・欄が空に戻らない: %v", tt.Texts())
	}
	if !wait(func() bool { return f.m.Running("d00", 8766) }) {
		t.Fatal("貼らない")
	}
	before := f.sp.count()
	rename("管理画面", "DB")
	if !tt.HasExactText("接続待ち・DB") {
		t.Fatalf("直せない: %v", tt.Texts())
	}
	rename("DB", "")
	if !tt.HasExactText("接続待ち") {
		t.Fatalf("消せない: %v", tt.Texts())
	}
	rename("", "API")
	if !tt.HasExactText("接続待ち・API") || !f.m.Running("d00", 8766) || f.sp.count() != before {
		t.Fatalf("後から付けられない・貼り直した: %v", tt.Texts())
	}
	f.must(tt.Click("d00:8766 を編集"))
	tt.Frame()
	f.must(tt.Click("取消"))
	tt.Frame()
	if value(tt, "ニックネーム") != "" {
		t.Fatal("取消で空に戻らない")
	}
}
