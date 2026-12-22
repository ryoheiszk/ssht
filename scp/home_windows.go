package scp

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

// [[SPEC-7]]

func Downloads() string {
	p, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if err != nil {
		return home()
	}
	return p + string(filepath.Separator)
}
