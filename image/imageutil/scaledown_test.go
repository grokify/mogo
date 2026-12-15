package imageutil

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"testing"
)

func scalePattern(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(3, 5, 3+w, 5+h))
	for y := range h {
		for x := range w {
			img.Set(3+x, 5+y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 13), B: uint8((x ^ y) * 3), A: 255}) //nolint:gosec // test pattern wraps on purpose
		}
	}
	return img
}

// TestScaleDownGolden pins ScaleDown's output, so pictures published from it
// keep their bytes.
func TestScaleDownGolden(t *testing.T) {
	tests := []struct {
		w, h, max int
		size      image.Point
		sha256    string
	}{
		{400, 300, 128, image.Pt(128, 96), "5d05b49f04e01543af012b0e6357c39f11c4384a3f63b32bd63aecf089545c2c"},
		{301, 977, 100, image.Pt(30, 100), "a43c50c28ccf2790ea79bd361b7ac8738f7b0c8ea64fc332341c4483af8240e1"},
		{1000, 3, 7, image.Pt(7, 1), "661bcee671b04fe31ad4299d61d9e1792e5893e6362476ebc4551eff69ec1b98"},
	}
	for _, tt := range tests {
		out, ok := ScaleDown(scalePattern(tt.w, tt.h), tt.max).(*image.RGBA)
		if !ok {
			t.Fatalf("%dx%d: not *image.RGBA", tt.w, tt.h)
		}
		if out.Rect.Size() != tt.size {
			t.Errorf("%dx%d to %d: size %v, want %v", tt.w, tt.h, tt.max, out.Rect.Size(), tt.size)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(out.Pix)); got != tt.sha256 {
			t.Errorf("%dx%d to %d: sha256 %s, want %s", tt.w, tt.h, tt.max, got, tt.sha256)
		}
	}
}

func TestScaleDownNeverEnlarges(t *testing.T) {
	src := scalePattern(40, 30)
	for _, m := range []int{40, 100, 0, -1} {
		if ScaleDown(src, m) != src {
			t.Errorf("max %d: image was changed", m)
		}
	}
}

func TestScaleDownAverages(t *testing.T) {
	// Two columns, black and white, average to mid-grey (stored as 8-bit RGBA).
	src := image.NewGray(image.Rect(0, 0, 2, 1))
	src.SetGray(1, 0, color.Gray{Y: 255})
	r, g, b, a := ScaleDown(src, 1).At(0, 0).RGBA()
	if r != 0x7f7f || g != 0x7f7f || b != 0x7f7f || a != 0xffff {
		t.Errorf("average = %x %x %x %x", r, g, b, a)
	}
}

func TestFlatten(t *testing.T) {
	opaque := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 3; i < len(opaque.Pix); i += 4 {
		opaque.Pix[i] = 255
	}
	if Flatten(opaque, color.White) != image.Image(opaque) {
		t.Error("an opaque image should be returned as it is")
	}
	clear := image.NewNRGBA(image.Rect(5, 5, 7, 7))
	clear.Set(5, 5, color.NRGBA{R: 255, A: 255})
	out := Flatten(clear, color.White)
	if out.Bounds() != clear.Bounds() {
		t.Errorf("bounds %v, want %v", out.Bounds(), clear.Bounds())
	}
	if r, g, b, _ := out.At(6, 6).RGBA(); r != 0xffff || g != 0xffff || b != 0xffff {
		t.Errorf("clear pixel = %x %x %x, want white", r, g, b)
	}
	if r, g, _, _ := out.At(5, 5).RGBA(); r != 0xffff || g != 0 {
		t.Errorf("opaque red pixel changed: %x %x", r, g)
	}
}
