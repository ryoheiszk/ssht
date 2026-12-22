package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"ssht/scp"
)

// [[SPEC-7]]

func TestScpHelper(t *testing.T) {
	mode := os.Getenv("SCP_HELPER")
	if mode == "" {
		return
	}
	if dst := os.Args[len(os.Args)-1]; !strings.Contains(dst[2:], ":") {
		os.WriteFile(dst, make([]byte, 1000), 0o644)
	}
	switch mode {
	case "slow":
		time.Sleep(time.Minute)
	case "fail":
		os.Stderr.WriteString("scp: no such file\n")
		os.Exit(1)
	}
	os.Exit(0)
}

var tree = map[string]string{
	scp.Find("~/", 3):      "./Docs/\n./Docs/deep/\n./Docs/deep/x/\n./data.csv\n./notes.txt\n./ok\n./Docs/a.txt\n",
	scp.Find("~/Docs/", 0): "./deep/\n./deep/x/\n./deep/x/y/\n./a.txt\n./deep/x/y/z.txt\n",
	"ls -1Ap -- ~/'big/'":  ".git/\na\nb/\n",
	"ls -1Ap -- ~/''":      ".bashrc\n.config/\nDocs/\ndata.csv\nnotes.txt\nok\n",
}

type remote struct {
	mu   sync.Mutex
	cmds []string
}

func (r *remote) run(host, cmd string) (string, error) {
	r.mu.Lock()
	r.cmds = append(r.cmds, cmd)
	r.mu.Unlock()
	if out, ok := tree[cmd]; ok {
		return out, nil
	}
	switch {
	case strings.Contains(cmd, "big") && strings.Contains(cmd, "find"):
		return strings.Repeat("./f\n", 20000), nil
	case strings.HasPrefix(cmd, "du"):
		return "2048\tx\n", nil
	case strings.Contains(cmd, "garbage"):
		return "welcome\n", nil
	case strings.Contains(cmd, "exists"):
		return "motd\ny\n", nil
	case strings.HasPrefix(cmd, "if test"):
		return "motd\nn\n", nil
	}
	return "", nil
}

func (r *remote) ran(cmd string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.cmds, cmd)
}

func fakeScp(t *testing.T) (*scp.Manager, *remote) {
	r := &remote{}
	m := scp.New(func() {})
	m.Every = 20 * time.Millisecond
	m.Run = r.run
	m.Cmd = func(args []string) *exec.Cmd {
		src := args[len(args)-2]
		c := exec.Command(os.Args[0], "-test.run=^TestScpHelper$", "--", args[len(args)-1])
		c.Env = append(os.Environ(), "SCP_HELPER="+filepath.Base(src[strings.LastIndex(src, ":")+1:]))
		return c
	}
	t.Cleanup(m.StopAll)
	return m, r
}

func TestScpArgs(t *testing.T) {
	ssh := strings.Join(scp.SSHArgs("d00", "ls -1Ap -- "+scp.Quote("~/a b/")), " ")
	for _, want := range []string{"BatchMode=yes", "ConnectTimeout=", "ServerAliveInterval=", " d00 ", "ls -1Ap -- ~/'a b/'"} {
		if !strings.Contains(ssh, want) {
			t.Errorf("%q に %q が無い", ssh, want)
		}
	}
	down := scp.Args("d00", "~/x", `C:\dl\x`, false)
	up := scp.Args("d00", "~/x", `C:\dl\x`, true)
	if down[0] != "-r" || !slices.Contains(down, "BatchMode=yes") || !reflect.DeepEqual(down[len(down)-2:], []string{"d00:~/x", `C:\dl\x`}) {
		t.Errorf("ダウンロードの引数: %q", down)
	}
	if !reflect.DeepEqual(up[len(up)-2:], []string{`C:\dl\x`, "d00:~/x"}) {
		t.Errorf("アップロードの引数: %q", up)
	}
}

func TestMatch(t *testing.T) {
	names := []string{"Docs/", "data.csv", "xd"}
	if got := scp.Match("~/D", names, false); !reflect.DeepEqual(got, []string{"~/Docs/", "~/data.csv"}) {
		t.Errorf("前方一致: %q", got)
	}
	if got := scp.Match("~/D", names, true); !reflect.DeepEqual(got, []string{"~/Docs/"}) {
		t.Errorf("フォルダーだけ: %q", got)
	}
	dots := []string{".bashrc", ".config/", "Docs/"}
	if got := scp.Match("~/", dots, false); !reflect.DeepEqual(got, []string{"~/Docs/"}) {
		t.Errorf("隠しファイルを出した: %q", got)
	}
	if got := scp.Match("~/.c", dots, false); !reflect.DeepEqual(got, []string{"~/.config/"}) {
		t.Errorf(". を打っても隠しファイルが出ない: %q", got)
	}
	if got := scp.Match("~/data.csv", names, false); len(got) != 0 {
		t.Errorf("入力と同じものを出した: %q", got)
	}
	if got := scp.Match(`C:\dl\`, names, false); len(got) != 3 || got[0] != `C:\dl\Docs/` {
		t.Errorf("フォルダー部分: %q", got)
	}
}

func TestLocal(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "f.txt"), nil, 0o644)
	got, err := scp.Local(dir + string(filepath.Separator))
	slices.Sort(got)
	if err != nil || !reflect.DeepEqual(got, []string{"f.txt", "sub" + string(filepath.Separator)}) {
		t.Fatalf("%q %v", got, err)
	}
}
