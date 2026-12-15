package imageutil

import (
	"image"
	"image/color"
	"image/draw"
)

// ScaleDown returns img scaled so its longest side is at most maxSide, each
// output pixel the average of the block of source pixels it covers. Sides are
// rounded down, and never below one pixel. It never enlarges: an image already
// within the limit, or a maxSide of zero or less, returns img as it is. The
// result is opaque; transparency is dropped, so lay a transparent image onto a
// background first (see Flatten).
//
// Area averaging keeps fine detail such as lettering and die cracks without
// the ringing of interpolating filters, and gives the same bytes for the same
// input, so an output can be checked against its source. For enlarging or
// interpolated scaling, use Resize and its variants.
func ScaleDown(img image.Image, maxSide int) image.Image {
	r := img.Bounds()
	w, h := r.Dx(), r.Dy()
	if maxSide <= 0 || max(w, h) <= maxSide {
		return img
	}
	nw, nh := max(1, w*maxSide/max(w, h)), max(1, h*maxSide/max(w, h))
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := range nh {
		y0, y1 := r.Min.Y+y*h/nh, r.Min.Y+max((y+1)*h/nh, y*h/nh+1)
		for x := range nw {
			x0, x1 := r.Min.X+x*w/nw, r.Min.X+max((x+1)*w/nw, x*w/nw+1)
			var sr, sg, sb, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, _ := img.At(xx, yy).RGBA()
					sr, sg, sb, n = sr+uint64(cr), sg+uint64(cg), sb+uint64(cb), n+1
				}
			}
			dst.Set(x, y, color.RGBA64{R: uint16(sr / n), G: uint16(sg / n), B: uint16(sb / n), A: 0xffff}) //nolint:gosec // averages of 16-bit values fit in 16 bits
		}
	}
	return dst
}

// Flatten lays an image with transparency onto a solid background, as a page
// shows it, for formats such as JPEG that have none: a transparent PNG's
// background would otherwise come out as whatever colour its clear pixels
// store, usually black. An image that reports itself opaque is returned as it
// is; otherwise the result is a new *image.RGBA with img's bounds.
func Flatten(img image.Image, bg color.Color) image.Image {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return img
	}
	r := img.Bounds()
	dst := image.NewRGBA(r)
	draw.Draw(dst, r, image.NewUniform(bg), image.Point{}, draw.Src)
	draw.Draw(dst, r, img, r.Min, draw.Over)
	return dst
}
