package tests

import (
	"fmt"
	"net"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// [[SPEC-6]]

func TestGUIHostPick(t *testing.T) {
	f := newFixture(t)
	tt := f.tt
	f.must(tt.Focus("ホスト"))
	tt.Type("p")
	tt.Frame()
	f.press(ui.KeyTab)
	if v := f.value("ホスト"); v != "p01" || !tt.Focused("ポート") {
		t.Fatalf("Tab で候補を確定しない: %q", v)
	}
	f.retype("ホスト", "d00")
	f.press(ui.KeyTab)
	if v := f.value("ホスト"); v != "d00" {
		t.Fatalf("全部打った名前が別のホストに化けた: %q", v)
	}
	f.retype("ホスト", "0")
	f.press(ui.KeyDown, ui.KeyEnter)
	if v := f.value("ホスト"); v != "p01" || len(f.st.Tunnels) != 0 {
		t.Fatalf("Enter で選んだ候補を確定しない: %q %+v", v, f.st.Tunnels)
	}
}

func TestGUIOpen(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	f := newFixture(t)
	tt := f.tt
	name := fmt.Sprintf("d00:%d をブラウザーで開く", port)
	f.add("d00", fmt.Sprint(port))
	if !wait(func() bool { f.app.Tick(); tt.Frame(); return tt.Click(name) == nil }) {
		t.Fatalf("接続中に ↗ が出ない: %q", tt.Texts())
	}
	if url := fmt.Sprintf("http://localhost:%d", port); !slices.Contains(tt.OpenedURLs(), url) {
		t.Fatalf("%s を開かない: %q", url, tt.OpenedURLs())
	}
	f.must(tt.Click(fmt.Sprintf("d00:%d の接続", port)))
	f.app.Tick()
	tt.Frame()
	if tt.Click(name) == nil {
		t.Fatal("停止中も ↗ が出る")
	}
}
