package tests

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// [[SPEC-8]]

func TestUpdateConfig(t *testing.T) {
	b, err := os.ReadFile("../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Identifier string
		Version    string
		Updates    struct{ PublicKey, Github string }
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if k, err := base64.StdEncoding.DecodeString(c.Updates.PublicKey); err != nil || len(k) != 32 {
		t.Errorf("公開鍵が無い: %q", c.Updates.PublicKey)
	}
	if c.Identifier != "com.ryoheiszk.ssht" || c.Updates.Github != "ryoheiszk/ssht" {
		t.Errorf("識別子か配布元が違う: %+v", c)
	}
	log, _ := os.ReadFile("../CHANGELOG.md")
	if !strings.Contains(string(log), "\n## "+c.Version+"\n") {
		t.Errorf("CHANGELOG.md に ## %s が無い", c.Version)
	}
	out, err := exec.Command("git", "-C", "..", "ls-files").Output()
	if err != nil || strings.Contains(string(out), ".key\n") {
		t.Errorf("秘密鍵がリポジトリにある: %v", err)
	}
}
