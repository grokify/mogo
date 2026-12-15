package imageutil

import "image"

// Orient turns and mirrors img as EXIF orientation o (1 to 8) says, so it
// displays upright; see the exif package's Orientation. Orientations 5 to 8
// swap the width and height. An orientation of 1, or one out of range,
// returns img as it is; otherwise the result is a new *image.RGBA with its
// origin at zero.
func Orient(img image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return img
	}
	r := img.Bounds()
	w, h := r.Dx(), r.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch o {
			case 2: // mirrored
				dx, dy = w-1-x, y
			case 3: // turned 180°
				dx, dy = w-1-x, h-1-y
			case 4: // flipped
				dx, dy = x, h-1-y
			case 5: // mirrored and turned 270° clockwise
				dx, dy = y, x
			case 6: // turned 90° clockwise to display
				dx, dy = h-1-y, x
			case 7: // mirrored and turned 90° clockwise
				dx, dy = h-1-y, w-1-x
			case 8: // turned 270° clockwise to display
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, img.At(r.Min.X+x, r.Min.Y+y))
		}
	}
	return dst
}

// FlipHorizontal mirrors img left to right, as a new *image.RGBA.
func FlipHorizontal(img image.Image) *image.RGBA {
	return toRGBA(Orient(img, 2))
}

// FlipVertical mirrors img top to bottom, as a new *image.RGBA.
func FlipVertical(img image.Image) *image.RGBA {
	return toRGBA(Orient(img, 4))
}

func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	panic("imageutil: Orient did not return *image.RGBA") // orientations 2 to 8 always do
}
