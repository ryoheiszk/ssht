//go:build windows

package tests

import (
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ssht/autostart"
)

// [[SPEC-4]]

func TestAutostart(t *testing.T) {
	dir := t.TempDir()
	a := autostart.New(dir, `C:\Windows\notepad.exe`)
	if a.Enabled() {
		t.Fatal("最初から ON")
	}
	if err := a.Enable(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ssht.lnk")); err != nil || !a.Enabled() {
		t.Fatal("ショートカットが無い")
	}
	if err := a.Disable(); err != nil {
		t.Fatal(err)
	}
	if a.Enabled() {
		t.Fatal("OFF にならない")
	}
}

// [[SPEC-8]]
func TestRepoint(t *testing.T) {
	programs := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")
	if !autostart.Installed(filepath.Join(programs, "ssht", "ssht.exe")) || autostart.Installed(`C:\src\ssht\dist\ssht.exe`) || autostart.Installed(filepath.Join(programs+"x", "ssht.exe")) {
		t.Fatal("インストール先かどうかを見分けない")
	}
	dir := t.TempDir()
	if err := autostart.New(dir, `C:\Windows\notepad.exe`).Repoint(); err != nil || autostart.New(dir, "").Enabled() {
		t.Fatalf("OFF なのにショートカットを作った: %v", err)
	}
	if err := autostart.New(dir, `C:\Windows\notepad.exe`).Enable(); err != nil {
		t.Fatal(err)
	}
	if err := autostart.New(dir, `C:\Windows\System32\calc.exe`).Repoint(); err != nil {
		t.Fatal(err)
	}
	script := `(New-Object -ComObject WScript.Shell).CreateShortcut($env:PT_LINK).TargetPath`
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.Env = append(os.Environ(), "PT_LINK="+filepath.Join(dir, "ssht.lnk"))
	out, err := c.Output()
	if err != nil || !strings.EqualFold(strings.TrimSpace(string(out)), `C:\Windows\System32\calc.exe`) {
		t.Fatalf("今の exe に向け直さない: %q %v", out, err)
	}
}

func TestGUISubsystem(t *testing.T) {
	out := filepath.Join(t.TempDir(), "pt.exe")
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "build.ps1", "-Out", out)
	cmd.Dir = ".."
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	f, err := pe.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if h, ok := f.OptionalHeader.(*pe.OptionalHeader64); !ok || h.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI {
		t.Fatalf("GUI でない: %+v", f.OptionalHeader)
	}
}
