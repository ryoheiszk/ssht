package autostart

import (
	"errors"
	"os"
	"path/filepath"
)

// [[SPEC-4]]

const Flag = "--login"

type Autostart struct {
	link   string
	target string
}

func New(dir, target string) Autostart {
	return Autostart{link: filepath.Join(dir, name), target: target}
}

func (a Autostart) Enabled() bool {
	_, err := os.Stat(a.link)
	return err == nil
}

func (a Autostart) Enable() error {
	if a.target == "" {
		return errors.New("exe の場所が分からない")
	}
	return a.create()
}

func (a Autostart) Disable() error {
	err := os.Remove(a.link)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
