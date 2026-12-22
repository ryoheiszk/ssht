package tests

import (
	"reflect"
	"strings"
	"testing"

	"ssht/hosts"
)

// [[SPEC-3]]

func TestParse(t *testing.T) {
	cfg := `
Host *
  ServerAliveInterval 30
host a b # memo
  HostName 1.2.3.4
Host  c-?  d
Host=e
Host = "f"
Host a
# Host g
Match all
`
	got := hosts.Parse(strings.NewReader(cfg))
	if want := []string{"a", "b", "d", "e", "f"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
