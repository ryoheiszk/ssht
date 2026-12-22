package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"ssht/proc"
)

// [[SPEC-4]]

const name = "ssht.lnk"

func Dir() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup")
}

func (a Autostart) create() error {
	script := `$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:PT_LINK);$s.TargetPath=$env:PT_TARGET;$s.Arguments=$env:PT_ARGS;$s.WorkingDirectory=Split-Path $env:PT_TARGET;$s.Save()`
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	c.Env = append(os.Environ(), "PT_LINK="+a.link, "PT_TARGET="+a.target, "PT_ARGS="+Flag)
	proc.Hide(c)
	if b, err := c.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(b)))
	}
	return nil
}
