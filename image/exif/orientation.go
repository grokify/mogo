package exif

import "encoding/binary"

// Orientation values of the EXIF orientation tag, as the picture is stored
// relative to how it displays.
const (
	OrientationNormal     = 1 // upright
	OrientationMirrored   = 2 // mirrored left to right
	OrientationRotated180 = 3 // turned 180°
	OrientationFlipped    = 4 // mirrored top to bottom
	OrientationTransposed = 5 // mirrored, then turned 270° clockwise to display
	OrientationRotated90  = 6 // turned 90° clockwise to display
	OrientationTransverse = 7 // mirrored, then turned 90° clockwise to display
	OrientationRotated270 = 8 // turned 270° clockwise to display
)

// Orientation returns the EXIF orientation of a JPEG, 1 to 8, read from its
// APP1 segment without decoding the picture. It returns 1 when the data is not
// a JPEG, has no EXIF segment or no orientation tag, or the tag is out of
// range. Orientations 5 to 8 swap the displayed width and height.
func Orientation(b []byte) int {
	if len(b) < 4 || b[0] != 0xFF || b[1] != 0xD8 {
		return OrientationNormal
	}
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		marker := b[i+1]
		n := int(binary.BigEndian.Uint16(b[i+2:]))
		if marker == 0xDA || n < 2 || i+2+n > len(b) {
			break
		}
		seg := b[i+4 : i+2+n]
		if marker == 0xE1 && len(seg) > 6 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + n
	}
	return OrientationNormal
}

// tiffOrientation reads the orientation tag from the first IFD of EXIF TIFF
// data.
func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return OrientationNormal
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return OrientationNormal
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd < 0 || ifd+2 > len(t) {
		return OrientationNormal
	}
	count := int(bo.Uint16(t[ifd:]))
	for k := range count {
		e := ifd + 2 + 12*k
		if e+12 > len(t) {
			break
		}
		if bo.Uint16(t[e:]) == TagOrientation {
			if o := int(bo.Uint16(t[e+8:])); o >= OrientationNormal && o <= OrientationRotated270 {
				return o
			}
			return OrientationNormal
		}
	}
	return OrientationNormal
}
