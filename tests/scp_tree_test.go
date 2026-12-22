package tests

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"ssht/scp"
)

// [[SPEC-7]]

func (r *remote) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.cmds)
}

func list(t *testing.T, tr *scp.Tree, host, dir string, hidden bool) []string {
	t.Helper()
	got, err := tr.List(host, dir, hidden)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	return got
}

func TestFind(t *testing.T) {
	f := scp.Find("~/a b/", 3)
	for _, want := range []string{"cd -- ~/'a b/' && ", "-mindepth 1 -maxdepth 3 -name '.*' -prune -o", "-type d -exec printf '%s/\\n' {} +", "! -type d -print", "head -n 20000"} {
		if !strings.Contains(f, want) {
			t.Errorf("%q に %q が無い", f, want)
		}
	}
	if strings.Contains(scp.Find("~/", 0), "-maxdepth") {
		t.Error("全階層なのに深さを絞った")
	}
}

func TestTree(t *testing.T) {
	r := &remote{}
	tr := scp.NewTree(r.run)
	if got := list(t, tr, "d00", "~/", false); !reflect.DeepEqual(got, []string{"Docs/", "data.csv", "notes.txt", "ok"}) {
		t.Fatalf("3 階層の一覧: %q", got)
	}
	n := r.count()
	if got := list(t, tr, "d00", "~/Docs/deep/", false); !reflect.DeepEqual(got, []string{"x/"}) || r.count() != n {
		t.Fatalf("覚えた一覧を使わない: %q %q", got, r.cmds)
	}
	if !tr.Deep("d00", "~/Docs/") {
		t.Fatal("掘った先を全階層取らない")
	}
	n = r.count()
	if got := list(t, tr, "d00", "~/Docs/deep/x/y/", false); !reflect.DeepEqual(got, []string{"z.txt"}) || r.count() != n {
		t.Fatalf("全階層の一覧を使わない: %q %q", got, r.cmds)
	}
	if tr.Deep("d00", "~/Docs/") || tr.Deep("d00", "~/Docs/deep/") || tr.Deep("d00", "~/") {
		t.Fatal("取った場所をまた取りに行った")
	}
	if got := list(t, tr, "d00", "~/", true); !slices.Contains(got, ".bashrc") || !slices.Contains(got, ".config/") || !slices.Contains(got, "Docs/") {
		t.Fatalf("隠しファイルを取らない: %q", got)
	}
	if got := list(t, tr, "d00", "~/", false); slices.Contains(got, ".bashrc") {
		t.Fatalf("隠しファイルを出した: %q", got)
	}
	if tr.Deep("d00", "~/big/") || tr.Deep("d00", "") {
		t.Fatal("上限で切れた一覧を使ったか、空のパスで取りに行った")
	}
	if got := list(t, tr, "d00", "~/big/", false); !reflect.DeepEqual(got, []string{"a", "b/"}) {
		t.Fatalf("上限で切れたとき ls で取り直さない: %q", got)
	}
	n = r.count()
	tr.Reset()
	list(t, tr, "d00", "~/", false)
	list(t, tr, "p01", "~/", false)
	if r.count() != n+2 {
		t.Fatalf("開き直し・ホストの切り替えで取り直さない: %q", r.cmds[n:])
	}
}
