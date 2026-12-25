package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ssht/gui"
	"ssht/scp"
	"ssht/store"
	"ssht/tunnel"
)

// [[SPEC-3]]

func TestResume(t *testing.T) {
	st, _ := store.Load(filepath.Join(t.TempDir(), "tunnels.json"))
	for _, h := range []string{"a", "b", "gone"} {
		st.Add(h, 1, "")
	}
	st.Add("c", 2, "")
	st.Set("a", 1, true)
	st.Set("c", 2, true)
	st.Tunnels[1].On = true
	st.Add("gone", 3, "")
	st.Set("gone", 3, true)
	m := tunnel.New((&spawns{}).cmd("sleep"), time.Hour, func() {})
	defer m.StopAll()
	gui.New(st, m, scp.New(func() {}), &fakeLogin{}, func() []string { return []string{"a", "b", "c"} }).Resume()
	if !wait(func() bool { return m.Running("a", 1) && m.Running("c", 2) }) {
		t.Fatal("ON だったものを貼らない")
	}
	time.Sleep(200 * time.Millisecond)
	if m.Running("b", 1) || m.Running("gone", 3) {
		t.Fatal("同じポートの 2 つ目か、config に無いホストを貼った")
	}
}

func TestBrokenJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tunnels.json")
	os.WriteFile(path, []byte("{broken"), 0o644)
	st, err := store.Load(path)
	if err == nil || !strings.Contains(err.Error(), "退避") {
		t.Fatalf("壊れた JSON を知らせない: %v", err)
	}
	if b, _ := os.ReadFile(path + ".bad"); string(b) != "{broken" {
		t.Fatal("退避していない")
	}
	if err := st.Add("a", 1, ""); err != nil {
		t.Fatal(err)
	}
}

func TestSamePortStops(t *testing.T) {
	f := newFixture(t)
	f.add("d00", "8766")
	f.add("p01", "8766")
	if !wait(func() bool { return f.m.Running("p01", 8766) && !f.m.Running("d00", 8766) }) {
		t.Fatal("前のホストのトンネルが止まらない")
	}
}
