package tests

import (
	"bytes"
	"image/png"
	"testing"

	"ssht/icon"
)

// [[SPEC-5]]

func TestIcon(t *testing.T) {
	on, off := icon.Get(true), icon.Get(false)
	for _, b := range [][]byte{on, off} {
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
			t.Fatalf("サイズ %v", img.Bounds())
		}
	}
	if bytes.Equal(on, off) {
		t.Fatal("接続中と未接続が同じ")
	}
}
