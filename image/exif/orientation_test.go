package exif

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"testing"
)

// withOrientation inserts an EXIF segment with orientation o, in byte order bo,
// after a JPEG's SOI marker.
func withOrientation(t *testing.T, jpg []byte, bo binary.ByteOrder, o uint16) []byte {
	t.Helper()
	var tiff bytes.Buffer
	if bo == binary.LittleEndian {
		tiff.WriteString("II")
	} else {
		tiff.WriteString("MM")
	}
	for _, v := range []any{uint16(42), uint32(8), uint16(1), TagOrientation, uint16(3), uint32(1), o, uint16(0), uint32(0)} {
		if err := binary.Write(&tiff, bo, v); err != nil {
			t.Fatal(err)
		}
	}
	seg := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	app1 := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(app1[2:], uint16(len(seg)+2)) //nolint:gosec // a small test segment
	out := append([]byte{}, jpg[:2]...)
	out = append(out, app1...)
	out = append(out, seg...)
	return append(out, jpg[2:]...)
}

func TestOrientation(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	plain := buf.Bytes()
	if got := Orientation(plain); got != OrientationNormal {
		t.Errorf("no EXIF: got %d, want 1", got)
	}
	for _, bo := range []binary.ByteOrder{binary.BigEndian, binary.LittleEndian} {
		for o := uint16(1); o <= 8; o++ {
			if got := Orientation(withOrientation(t, plain, bo, o)); got != int(o) {
				t.Errorf("%v orientation %d: got %d", bo, o, got)
			}
		}
		if got := Orientation(withOrientation(t, plain, bo, 9)); got != OrientationNormal {
			t.Errorf("%v out of range: got %d, want 1", bo, got)
		}
	}
	for name, b := range map[string][]byte{
		"empty":     nil,
		"png":       []byte("\x89PNG\r\n\x1a\n"),
		"truncated": withOrientation(t, plain, binary.BigEndian, 6)[:12],
	} {
		if got := Orientation(b); got != OrientationNormal {
			t.Errorf("%s: got %d, want 1", name, got)
		}
	}
}
