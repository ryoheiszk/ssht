package tests

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"ssht/store"
)

// [[SPEC-3]] [[SPEC-6]]

func TestEdit(t *testing.T) {
	st, _ := store.Load(t.TempDir() + "/t.json")
	st.Add("d00", 1, "")
	st.Add("p01", 2, "")
	fails := func(h string, p int, th string, tp int) bool { _, err := st.Edit(h, p, th, tp, ""); return err != nil }
	if !fails("d00", 1, "p01", 2) || !fails("d00", 1, "d00", 0) || !fails("zzz", 1, "d00", 3) {
		t.Fatal("重複・不正なポート・無い行を弾かない")
	}
	if _, err := st.Edit("d00", 1, "d00", 1, ""); err != nil {
		t.Fatalf("変えずに適用できない: %v", err)
	}
	if prev, err := st.Edit("d00", 1, "d00-old", 3, ""); err != nil || prev.Host != "d00" || prev.Port != 1 {
		t.Fatalf("前の行を返さない: %+v %v", prev, err)
	}
	want := []store.Tunnel{{Host: "d00-old", Port: 3}, {Host: "p01", Port: 2}}
	if !reflect.DeepEqual(st.Tunnels, want) {
		t.Fatalf("並びを保って書き換えない: %+v", st.Tunnels)
	}
}

func TestGUIEdit(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	f.add("d00", "8766")
	f.add("p01", "9000")
	f.must(tt.Click("d00:8766 を編集"))
	tt.Frame()
	if value(tt, "ホスト") != "d00" || value(tt, "ポート") != "8766" || !tt.HasExactText("適用") || tt.HasExactText("追加") {
		t.Fatalf("追加欄に入らない・適用にならない: %v", tt.Texts())
	}
	f.must(tt.Click("取消"))
	tt.Frame()
	if value(tt, "ホスト") != "" || value(tt, "ポート") != "" || !tt.HasExactText("追加") {
		t.Fatalf("取消で戻らない: %v", tt.Texts())
	}
	f.must(tt.Click("d00:8766 を編集"))
	tt.Frame()
	f.must(tt.Focus("ホスト"))
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("p01")
	f.must(tt.Focus("ポート"))
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("9000")
	f.must(tt.Click("適用"))
	tt.Frame()
	if f.st.Tunnels[0].Port != 8766 || !tt.HasExactText("適用") || !tt.HasText("登録済み: p01:9000") {
		t.Fatalf("重複を通した・編集をやめた: %+v %v", f.st.Tunnels, tt.Texts())
	}
	f.must(tt.Focus("ホスト"))
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("d00")
	f.must(tt.Focus("ポート"))
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("8777")
	f.must(tt.Click("適用"))
	tt.Frame()
	want := []store.Tunnel{{Host: "d00", Port: 8777, On: true}, {Host: "p01", Port: 9000, On: true}}
	if !reflect.DeepEqual(f.st.Tunnels, want) || tt.HasExactText("適用") {
		t.Fatalf("反映されない: %+v %v", f.st.Tunnels, tt.Texts())
	}
	if !wait(func() bool { return f.m.Running("d00", 8777) && !f.m.Running("d00", 8766) }) {
		t.Fatal("新しいポートで貼り直さない")
	}
}

func TestGUIEditToggled(t *testing.T) {
	for _, on := range []bool{true, false} {
		f := newFixture(t)
		tt := f.tt
		f.add("d00", "8766")
		if !on {
			f.must(tt.Click("d00:8766 の接続"))
			tt.Frame()
		}
		f.must(tt.Click("d00:8766 を編集"))
		tt.Frame()
		f.must(tt.Click("d00:8766 の接続"))
		tt.Frame()
		f.must(tt.Focus("ポート"))
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("8777")
		f.must(tt.Click("適用"))
		tt.Frame()
		if f.st.Tunnels[0].On == on || !wait(func() bool { return f.m.Running("d00", 8777) != on && !f.m.Running("d00", 8766) }) {
			t.Fatalf("編集中の切り替え（%v から）を反映しない: %+v", on, f.st.Tunnels)
		}
	}
}

func TestGUIEditReopen(t *testing.T) {
	f := newFixture(t)
	f.add("d00", "8766")
	f.must(f.tt.Click("d00:8766 を編集"))
	f.tt.Frame()
	f.app.Refresh()
	f.tt.Frame()
	if value(f.tt, "ホスト") != "" || value(f.tt, "ポート") != "" || !f.tt.HasExactText("追加") {
		t.Fatalf("開き直しても編集をやめない: %v", f.tt.Texts())
	}
}

func TestGUIEditRemoved(t *testing.T) {
	f := newFixture(t)
	f.add("d00", "8766")
	f.must(f.tt.Click("d00:8766 を編集"))
	f.tt.Frame()
	f.must(f.tt.Click("d00:8766 を削除"))
	f.tt.Frame()
	if value(f.tt, "ホスト") != "" || !f.tt.HasExactText("追加") {
		t.Fatalf("編集中の行を消しても編集をやめない: %v", f.tt.Texts())
	}
}

func value(tt *ui.Tester, label string) string {
	for _, n := range tt.Access().Nodes {
		if n.Label == label {
			return n.Value
		}
	}
	return "?"
}
