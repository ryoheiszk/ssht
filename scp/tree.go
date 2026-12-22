package scp

import (
	"slices"
	"strconv"
	"strings"
	"sync"
)

// [[SPEC-7]]

const (
	depth = 3
	limit = 20000
)

type Tree struct {
	run    func(host, cmd string) (string, error)
	mu     sync.Mutex
	gen    int
	host   string
	dirs   map[string][]string
	hidden map[string][]string
	roots  map[string]bool
	deep   map[string]bool
}

func NewTree(run func(host, cmd string) (string, error)) *Tree {
	t := &Tree{run: run}
	t.reset()
	return t
}

func (t *Tree) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reset()
}

func (t *Tree) reset() {
	t.gen++
	t.dirs, t.hidden = map[string][]string{}, map[string][]string{}
	t.roots, t.deep = map[string]bool{}, map[string]bool{}
}

func (t *Tree) use(host string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if host != t.host {
		t.reset()
		t.host = host
	}
	return t.gen
}

func (t *Tree) List(host, dir string, hidden bool) ([]string, error) {
	if host == "" || dir == "" {
		return nil, nil
	}
	gen := t.use(host)
	t.mu.Lock()
	names, ok := t.dirs[dir]
	dots, dok := t.hidden[dir]
	t.mu.Unlock()
	if !ok {
		out, err := t.run(host, Find(dir, depth))
		if err != nil {
			return nil, err
		}
		got, full := parse(dir, out, depth)
		if !full {
			all, err := t.ls(host, dir)
			if err != nil {
				return nil, err
			}
			got = map[string][]string{dir: slices.DeleteFunc(all, func(n string) bool { return strings.HasPrefix(n, ".") })}
		}
		t.merge(gen, got, func() { t.roots[dir] = true })
		names = got[dir]
	}
	if hidden && !dok {
		all, err := t.ls(host, dir)
		if err != nil {
			return nil, err
		}
		dots = slices.DeleteFunc(all, func(n string) bool { return !strings.HasPrefix(n, ".") })
		t.merge(gen, nil, func() { t.hidden[dir] = dots })
	}
	if !hidden {
		dots = nil
	}
	return append(slices.Clone(names), dots...), nil
}

func (t *Tree) ls(host, dir string) ([]string, error) {
	out, err := t.run(host, "ls -1Ap -- "+Quote(dir))
	return lines(out), err
}

func (t *Tree) Deep(host, dir string) bool {
	if host == "" || dir == "" {
		return false
	}
	t.mu.Lock()
	gen := t.gen
	if host != t.host || t.roots[dir] || t.covered(dir) {
		t.mu.Unlock()
		return false
	}
	t.deep[dir] = false
	t.mu.Unlock()
	out, err := t.run(host, Find(dir, 0))
	if err != nil {
		t.mu.Lock()
		if gen == t.gen {
			delete(t.deep, dir)
		}
		t.mu.Unlock()
		return false
	}
	got, full := parse(dir, out, 0)
	if !full {
		return false
	}
	return t.merge(gen, got, func() { t.deep[dir] = true })
}

func (t *Tree) covered(dir string) bool {
	if _, ok := t.deep[dir]; ok {
		return true
	}
	for k, full := range t.deep {
		if full && strings.HasPrefix(dir, k) {
			return true
		}
	}
	return false
}

func (t *Tree) merge(gen int, got map[string][]string, mark func()) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if gen != t.gen {
		return false
	}
	for k, v := range got {
		t.dirs[k] = v
	}
	mark()
	return true
}

func Find(dir string, depth int) string {
	f := "find . -mindepth 1"
	if depth > 0 {
		f += " -maxdepth " + strconv.Itoa(depth)
	}
	f += " -name '.*' -prune -o"
	return "cd -- " + Quote(dir) + " && { " + f + " -type d -exec printf '%s/\\n' {} +; " + f + " ! -type d -print; } | head -n " + strconv.Itoa(limit)
}

func parse(dir, out string, depth int) (map[string][]string, bool) {
	got := map[string][]string{dir: {}}
	ls := lines(out)
	for _, l := range ls {
		if !strings.HasPrefix(l, "./") {
			continue
		}
		rel := strings.TrimPrefix(l, "./")
		name := strings.TrimSuffix(rel, "/")
		i := strings.LastIndex(name, "/")
		parent := dir + name[:i+1]
		got[parent] = append(got[parent], rel[i+1:])
		if rel != name && (depth == 0 || strings.Count(name, "/")+1 < depth) {
			if _, ok := got[dir+rel]; !ok {
				got[dir+rel] = []string{}
			}
		}
	}
	return got, len(ls) < limit
}
