//go:build windows

package tests

import (
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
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
