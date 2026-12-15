package imageutil

import "image"

// Orient turns and mirrors img as EXIF orientation o (1 to 8) says, so it
// displays upright; see the exif package's Orientation. Orientations 5 to 8
// swap the width and height. An orientation of 1, or one out of range,
// returns img as it is. Otherwise the result is new, with its origin at zero:
// an *image.NRGBA or *image.RGBA source gives the same type, its pixels copied
// unchanged, and any other image gives an *image.RGBA.
func Orient(img image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return img
	}
	switch src := img.(type) {
	case *image.NRGBA:
		r := src.Rect
		dst := image.NewNRGBA(orientedRect(r.Dx(), r.Dy(), o))
		orientPix(dst.Pix, dst.Stride, src.Pix[src.PixOffset(r.Min.X, r.Min.Y):], src.Stride, r.Dx(), r.Dy(), o)
		return dst
	case *image.RGBA:
		r := src.Rect
		dst := image.NewRGBA(orientedRect(r.Dx(), r.Dy(), o))
		orientPix(dst.Pix, dst.Stride, src.Pix[src.PixOffset(r.Min.X, r.Min.Y):], src.Stride, r.Dx(), r.Dy(), o)
		return dst
	}
	r := img.Bounds()
	w, h := r.Dx(), r.Dy()
	dst := image.NewRGBA(orientedRect(w, h, o))
	for y := range h {
		for x := range w {
			dx, dy := orientXY(x, y, w, h, o)
			dst.Set(dx, dy, img.At(r.Min.X+x, r.Min.Y+y))
		}
	}
	return dst
}

// orientedRect is the bounds of a w by h image after orientation o.
func orientedRect(w, h, o int) image.Rectangle {
	if o >= 5 {
		return image.Rect(0, 0, h, w)
	}
	return image.Rect(0, 0, w, h)
}

// orientPix copies 4-byte pixels of a w by h image from src (starting at its
// first pixel) to their oriented places in dst.
func orientPix(dst []byte, dstStride int, src []byte, srcStride, w, h, o int) {
	for y := range h {
		row := src[y*srcStride : y*srcStride+4*w]
		for x := range w {
			dx, dy := orientXY(x, y, w, h, o)
			i := dy*dstStride + 4*dx
			copy(dst[i:i+4], row[4*x:4*x+4])
		}
	}
}

// orientXY is where pixel (x, y) of a w by h image goes under orientation o.
func orientXY(x, y, w, h, o int) (dx, dy int) {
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
	default:
		dx, dy = x, y
	}
	return dx, dy
}

// FlipHorizontal mirrors img left to right, as a new *image.RGBA.
func FlipHorizontal(img image.Image) *image.RGBA {
	return toRGBA(Orient(img, 2))
}

// FlipVertical mirrors img top to bottom, as a new *image.RGBA.
func FlipVertical(img image.Image) *image.RGBA {
	return toRGBA(Orient(img, 4))
}

// toRGBA returns img as an *image.RGBA, converting an *image.NRGBA.
func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	return ImageToRGBA(img)
}
