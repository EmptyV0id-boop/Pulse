package main

import (
	"image"
	"testing"
)

func TestHomeScreenArtwork(t *testing.T) {
	for _, size := range []int{180, 512} {
		img := icon(size, false).(*image.NRGBA)
		if !img.Opaque() {
			t.Fatalf("%dpx icon has transparent pixels", size)
		}
		for i := 0; i < size; i++ {
			for _, p := range []image.Point{{0, i}, {i, 0}, {size - 1, i}, {i, size - 1}} {
				c := img.NRGBAAt(p.X, p.Y)
				if c.B <= c.R || c.R <= c.G {
					t.Fatalf("unexpected rim at %v", p)
				}
			}
		}
	}
}
