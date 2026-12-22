package icon

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"strings"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// [[SPEC-5]]

//go:embed cable.svg
var cable string

const size = 32

var on, off = render("#22c55e"), render("#9ca3af")

func Get(connected bool) []byte {
	if connected {
		return on
	}
	return off
}

func render(color string) []byte {
	ic, err := oksvg.ReadIconStream(strings.NewReader(strings.ReplaceAll(cable, "currentColor", color)))
	if err != nil {
		panic(err)
	}
	ic.SetTarget(0, 0, size, size)
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	ic.Draw(rasterx.NewDasher(size, size, rasterx.NewScannerGV(size, size, img, img.Bounds())), 1)
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}
