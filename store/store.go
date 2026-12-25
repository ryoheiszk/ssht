package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// [[SPEC-3]]

type Tunnel struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	Name string `json:"name,omitempty"`
	On   bool   `json:"on"`
}

type Store struct {
	path    string
	broken  error
	Tunnels []Tunnel
}

func Path() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "ssht", "tunnels.json")
}

func Load(path string) (*Store, error) {
	s := &Store{path: path}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.broken = fmt.Errorf("設定を読めないため保存しない: %w", err)
		return s, s.broken
	}
	if err := json.Unmarshal(b, &s.Tunnels); err != nil {
		s.Tunnels = nil
		bad := path + ".bad"
		if rerr := os.Rename(path, bad); rerr != nil {
			s.broken = fmt.Errorf("設定が壊れていて退避もできないため保存しない: %w", rerr)
			return s, s.broken
		}
		return s, fmt.Errorf("設定が壊れていたため %s に退避した: %w", bad, err)
	}
	return s, nil
}

func Port(v string) (int, error) {
	p, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("ポートは 1〜65535 の整数: %q", v)
	}
	return p, nil
}

func (s *Store) Add(host string, port int, name string) error {
	if err := s.check(host, port, -1); err != nil {
		return err
	}
	return s.commit(append(slices.Clone(s.Tunnels), Tunnel{Host: host, Port: port, Name: strings.TrimSpace(name)}))
}

func (s *Store) check(host string, port, self int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("ポートは 1〜65535: %d", port)
	}
	if i := s.find(host, port); i >= 0 && i != self {
		return fmt.Errorf("登録済み: %s:%d", host, port)
	}
	return nil
}

func (s *Store) Edit(host string, port int, toHost string, toPort int, name string) (Tunnel, error) {
	i := s.find(host, port)
	if i < 0 {
		return Tunnel{}, fmt.Errorf("登録されていない: %s:%d", host, port)
	}
	if err := s.check(toHost, toPort, i); err != nil {
		return Tunnel{}, err
	}
	prev := s.Tunnels[i]
	next := slices.Clone(s.Tunnels)
	next[i].Host, next[i].Port, next[i].Name = toHost, toPort, strings.TrimSpace(name)
	return prev, s.commit(next)
}

func (s *Store) Remove(host string, port int) error {
	next := slices.DeleteFunc(slices.Clone(s.Tunnels), func(t Tunnel) bool { return t.Host == host && t.Port == port })
	return s.commit(next)
}

func (s *Store) Set(host string, port int, on bool) ([]Tunnel, error) {
	next := slices.Clone(s.Tunnels)
	var offs []Tunnel
	for i, t := range next {
		if t.Host == host && t.Port == port {
			next[i].On = on
		} else if on && t.On && t.Port == port {
			next[i].On = false
			offs = append(offs, next[i])
		}
	}
	if err := s.commit(next); err != nil {
		return nil, err
	}
	return offs, nil
}

func (s *Store) find(host string, port int) int {
	return slices.IndexFunc(s.Tunnels, func(t Tunnel) bool { return t.Host == host && t.Port == port })
}

func (s *Store) commit(next []Tunnel) error {
	if s.broken != nil {
		return s.broken
	}
	if err := write(s.path, next); err != nil {
		return err
	}
	s.Tunnels = next
	return nil
}

func write(path string, tunnels []Tunnel) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(tunnels, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
