package imageutil

import (
	"image"
	"image/color"
	"testing"
)

// grid is a 3x2 image whose pixels are numbered 1 to 6 in their red channel:
//
//	1 2 3
//	4 5 6
func grid() *image.RGBA {
	img := image.NewRGBA(image.Rect(10, 20, 13, 22))
	for y := range 2 {
		for x := range 3 {
			img.Set(10+x, 20+y, color.RGBA{R: uint8(1 + x + 3*y), A: 255}) //nolint:gosec // 1 to 6
		}
	}
	return img
}

func rows(img image.Image) [][]uint8 {
	b := img.Bounds()
	out := make([][]uint8, b.Dy())
	for y := range b.Dy() {
		for x := range b.Dx() {
			r, _, _, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out[y] = append(out[y], uint8(r>>8)) //nolint:gosec // a 16-bit channel shifted to 8 bits
		}
	}
	return out
}

func TestOrient(t *testing.T) {
	// The stored pixels for each orientation, and how they display upright.
	want := map[int][][]uint8{
		1: {{1, 2, 3}, {4, 5, 6}},
		2: {{3, 2, 1}, {6, 5, 4}},
		3: {{6, 5, 4}, {3, 2, 1}},
		4: {{4, 5, 6}, {1, 2, 3}},
		5: {{1, 4}, {2, 5}, {3, 6}},
		6: {{4, 1}, {5, 2}, {6, 3}},
		7: {{6, 3}, {5, 2}, {4, 1}},
		8: {{3, 6}, {2, 5}, {1, 4}},
	}
	for o, w := range want {
		got := rows(Orient(grid(), o))
		if len(got) != len(w) {
			t.Fatalf("orientation %d: %v, want %v", o, got, w)
		}
		for y := range w {
			for x := range w[y] {
				if got[y][x] != w[y][x] {
					t.Fatalf("orientation %d: %v, want %v", o, got, w)
				}
			}
		}
	}
	src := grid()
	if Orient(src, 1) != image.Image(src) || Orient(src, 0) != image.Image(src) || Orient(src, 9) != image.Image(src) {
		t.Error("orientation 1 or out of range should return the image as it is")
	}
}

func TestOrientMatchesRotate(t *testing.T) {
	for o, rot := range map[int]func(image.Image) *image.RGBA{6: Rotate90, 3: Rotate180, 8: Rotate270} {
		a, b := rows(Orient(grid(), o)), rows(rot(grid()))
		for y := range a {
			for x := range a[y] {
				if a[y][x] != b[y][x] {
					t.Fatalf("orientation %d differs from its rotation: %v vs %v", o, a, b)
				}
			}
		}
	}
}

func TestFlip(t *testing.T) {
	if got := rows(FlipHorizontal(grid())); got[0][0] != 3 || got[1][2] != 4 {
		t.Errorf("FlipHorizontal: %v", got)
	}
	if got := rows(FlipVertical(grid())); got[0][0] != 4 || got[1][2] != 3 {
		t.Errorf("FlipVertical: %v", got)
	}
}
