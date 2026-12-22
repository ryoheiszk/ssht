package hosts

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// [[SPEC-3]]

func Parse(r io.Reader) []string {
	seen := map[string]bool{}
	var out []string
	s := bufio.NewScanner(r)
	for s.Scan() {
		line, _, _ := strings.Cut(s.Text(), "#")
		f := strings.Fields(strings.Replace(line, "=", " ", 1))
		if len(f) < 2 || !strings.EqualFold(f[0], "host") {
			continue
		}
		for _, h := range f[1:] {
			h = strings.Trim(h, `"`)
			if h == "" || strings.ContainsAny(h, "*?!") || seen[h] {
				continue
			}
			seen[h] = true
			out = append(out, h)
		}
	}
	return out
}

func Load() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	f, err := os.Open(filepath.Join(home, ".ssh", "config"))
	if err != nil {
		return nil
	}
	defer f.Close()
	return Parse(f)
}
