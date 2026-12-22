package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"ssht/scp"
)

// [[SPEC-7]]

func job(m *scp.Manager, id int) scp.Job {
	for _, j := range m.List() {
		if j.ID == id {
			return j
		}
	}
	return scp.Job{}
}

func gone(p string) bool {
	_, err := os.Stat(p)
	return os.IsNotExist(err)
}

func TestScpExists(t *testing.T) {
	m, _ := fakeScp(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ok"), nil, 0o644)
	if err := m.Start("d00", "~/ok", dir, false); err == nil {
		t.Fatal("ローカルの同名を上書きした")
	}
	if err := m.Start("d00", "~/exists/", filepath.Join(dir, "ok"), true); err == nil {
		t.Fatal("リモートの同名を上書きした")
	}
	if err := m.Start("d00", "~/garbage/", filepath.Join(dir, "ok"), true); err == nil || err.Error() != "転送先を確かめられません" {
		t.Fatalf("確かめられないのに進めた: %v", err)
	}
	if len(m.List()) != 0 {
		t.Fatalf("一覧に残った: %+v", m.List())
	}
}

func TestScpTwice(t *testing.T) {
	m, _ := fakeScp(t)
	dir := t.TempDir()
	if err := m.Start("d00", "~/slow", dir, false); err != nil {
		t.Fatal(err)
	}
	if err := m.Start("d00", "~/slow", dir, false); err == nil || len(m.List()) != 1 {
		t.Fatalf("二重に始めた: %v", err)
	}
	if err := m.Start("p01", "~/SLOW", dir, false); err == nil || len(m.List()) != 1 {
		t.Fatalf("別ホストから同じローカルへ二重に始めた: %v", err)
	}
}

func TestScp(t *testing.T) {
	m, _ := fakeScp(t)
	dir := t.TempDir()
	for _, src := range []string{"~/slow", "~/ok", "~/fail"} {
		if err := m.Start("d00", src, dir, false); err != nil {
			t.Fatal(err)
		}
	}
	if !wait(func() bool { j := job(m, 1); return j.Bytes == 1000 && j.Total == 2048 && j.Percent() > 0.48 }) {
		t.Fatalf("進捗が出ない: %+v", m.List())
	}
	if !wait(func() bool { return job(m, 2).State == scp.Done && job(m, 3).State == scp.Failed }) {
		t.Fatalf("並行で終わらない: %+v", m.List())
	}
	if j := job(m, 3); j.Err != "scp: no such file" || gone(j.Local) {
		t.Fatalf("失敗の文が無いか、途中の物を消した: %+v", j)
	}
	if j := job(m, 2); j.Percent() != 1 || j.Bytes != j.Total {
		t.Fatalf("完了の表示が食い違う: %+v", j)
	}
	m.Remove(1)
	m.Stop(1)
	if !wait(func() bool { return job(m, 1).State == scp.Stopped }) || !gone(filepath.Join(dir, "slow")) {
		t.Fatalf("中止できない: %+v", m.List())
	}
	m.Remove(1)
	m.Remove(2)
	if l := m.List(); len(l) != 1 || l[0].ID != 3 {
		t.Fatalf("消せない: %+v", l)
	}
}

func TestScpQuit(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	m, _ := fakeScp(t)
	quit := scp.New(func() { mu.Lock(); calls++; mu.Unlock() })
	quit.Cmd, quit.Run, quit.Every = m.Cmd, m.Run, m.Every
	if err := quit.Start("d00", "~/slow", t.TempDir(), false); err != nil {
		t.Fatal(err)
	}
	quit.StopAll()
	mu.Lock()
	before := calls
	mu.Unlock()
	time.Sleep(10 * quit.Every)
	mu.Lock()
	defer mu.Unlock()
	if calls != before || job(quit, 1).State != scp.Stopped {
		t.Fatalf("終了の後に画面を更新したか、止まらない: %d→%d %+v", before, calls, quit.List())
	}
	if err := quit.Start("d00", "~/ok", t.TempDir(), false); err == nil {
		t.Fatal("終了中に始めた")
	}
}

func TestScpUp(t *testing.T) {
	m, r := fakeScp(t)
	var mu sync.Mutex
	var args [][]string
	cmd := m.Cmd
	m.Cmd = func(a []string) *exec.Cmd {
		mu.Lock()
		args = append(args, a)
		mu.Unlock()
		return cmd(a)
	}
	dir := t.TempDir()
	for _, n := range []string{"slow", "ok"} {
		os.WriteFile(filepath.Join(dir, n), make([]byte, 500), 0o644)
		if err := m.Start("d00", "~/in/", filepath.Join(dir, n), true); err != nil {
			t.Fatal(err)
		}
	}
	if !wait(func() bool { j := job(m, 1); return j.Total == 500 && j.Bytes == 2048 }) {
		t.Fatalf("進捗が出ない: %+v", m.List())
	}
	if !wait(func() bool { return job(m, 2).State == scp.Done }) || job(m, 2).Remote != "~/in/ok" {
		t.Fatalf("終わらない: %+v", m.List())
	}
	m.Stop(1)
	if !wait(func() bool { return job(m, 1).State == scp.Stopped }) || !r.ran("rm -rf -- ~/'in/slow'") {
		t.Fatalf("リモートの途中の物を消さない: %+v %q", m.List(), r.cmds)
	}
	mu.Lock()
	defer mu.Unlock()
	if a := args[1]; !reflect.DeepEqual(a[len(a)-2:], []string{filepath.Join(dir, "ok"), "d00:~/in/ok"}) {
		t.Fatalf("アップロードの向きで渡さない: %q", a)
	}
	for _, c := range []string{
		"if test -e ~/'in/ok' || test -L ~/'in/ok'; then echo y; else echo n; fi",
		"du -sb -- ~/'in/slow' 2>/dev/null || du -sk -- ~/'in/slow' | awk '{print $1*1024}'",
	} {
		if !r.ran(c) {
			t.Fatalf("%q を送らない: %q", c, r.cmds)
		}
	}
}
