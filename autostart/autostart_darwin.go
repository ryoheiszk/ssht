package autostart

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
)

// [[SPEC-4]]

const name = "app.ssht.plist"

func Dir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents")
}

func (a Autostart) create() error {
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>app.ssht</string>
	<key>ProgramArguments</key><array><string>%s</string><string>%s</string></array>
	<key>RunAtLoad</key><true/>
</dict>
</plist>
`, html.EscapeString(a.target), Flag)
	if err := os.MkdirAll(filepath.Dir(a.link), 0o755); err != nil {
		return err
	}
	return os.WriteFile(a.link, []byte(plist), 0o644)
}
