package tests

import (
	"path/filepath"
	"reflect"
	"testing"

	"ssht/store"
)

// [[SPEC-3]]

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x", "tunnels.json")
	s, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []int{0, 65536} {
		if s.Add("a", p, "") == nil {
			t.Errorf("範囲外 %d を弾かない", p)
		}
	}
	if err := s.Add("a", 8766, ""); err != nil {
		t.Fatal(err)
	}
	if s.Add("a", 8766, "") == nil {
		t.Error("重複を弾かない")
	}
	s.Add("a", 3000, "")
	s.Add("b", 22, "")
	s.Set("a", 8766, true)
	s.Remove("a", 3000)

	r, err := store.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.Tunnel{{Host: "a", Port: 8766, On: true}, {Host: "b", Port: 22}}
	if !reflect.DeepEqual(r.Tunnels, want) {
		t.Fatalf("got %+v want %+v", r.Tunnels, want)
	}
}

func TestSamePort(t *testing.T) {
	s, _ := store.Load(filepath.Join(t.TempDir(), "tunnels.json"))
	s.Add("a", 8766, "")
	s.Add("b", 8766, "")
	s.Add("c", 3000, "")
	s.Set("a", 8766, true)
	s.Set("c", 3000, true)
	offs, err := s.Set("b", 8766, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := []store.Tunnel{{Host: "a", Port: 8766}}; !reflect.DeepEqual(offs, want) {
		t.Fatalf("offs %+v", offs)
	}
	want := []store.Tunnel{{Host: "a", Port: 8766}, {Host: "b", Port: 8766, On: true}, {Host: "c", Port: 3000, On: true}}
	if !reflect.DeepEqual(s.Tunnels, want) {
		t.Fatalf("got %+v", s.Tunnels)
	}
}

func TestPort(t *testing.T) {
	if p, err := store.Port(" 8766 "); err != nil || p != 8766 {
		t.Fatalf("%d %v", p, err)
	}
	for _, v := range []string{"8766abc", "0x1f", "8766 9000", "", "0", "65536", "-1"} {
		if _, err := store.Port(v); err == nil {
			t.Errorf("%q を受け付けた", v)
		}
	}
}
