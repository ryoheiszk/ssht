package scp

import (
	"os"
	"path/filepath"
	"strings"
)

// [[SPEC-7]]

func Split(text string) (dir, rest string) {
	i := strings.LastIndexAny(text, `/\`)
	return text[:i+1], text[i+1:]
}

func Folder(name string) bool {
	return strings.HasSuffix(name, "/") || strings.HasSuffix(name, `\`)
}

func Match(text string, names []string, folders bool) []string {
	dir, rest := Split(text)
	rest = strings.ToLower(rest)
	dots := Hidden(text)
	var out []string
	for _, n := range names {
		if strings.HasPrefix(strings.ToLower(n), rest) && dir+n != text && (!folders || Folder(n)) && (dots || !strings.HasPrefix(n, ".")) {
			out = append(out, dir+n)
		}
	}
	return out
}

func Hidden(text string) bool {
	_, rest := Split(text)
	return strings.HasPrefix(rest, ".")
}

func Local(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(es))
	for _, e := range es {
		n := e.Name()
		if e.IsDir() {
			n += string(filepath.Separator)
		}
		names = append(names, n)
	}
	return names, nil
}

func Quote(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		return "~/" + Quote(strings.TrimPrefix(strings.TrimPrefix(p, "~"), "/"))
	}
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

func base(p string) string {
	_, name := Split(strings.TrimRight(p, `/\`))
	return name
}

func lines(out string) []string {
	var names []string
	for _, n := range strings.Split(out, "\n") {
		if n = strings.TrimRight(n, "\r"); n != "" {
			names = append(names, n)
		}
	}
	return names
}
