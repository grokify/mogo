package imageutil

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func encoded(t *testing.T, enc func(*bytes.Buffer, image.Image) error, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := enc(&buf, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// pngHeader is a PNG signature and IHDR chunk declaring w x h, with no pixel
// data: a small file claiming a huge picture.
func pngHeader(w, h uint32) []byte {
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr, w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 0 // 8-bit greyscale
	chunk := append([]byte("IHDR"), ihdr...)
	out := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d")
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

func TestCheckUpload(t *testing.T) {
	jpg := encoded(t, func(b *bytes.Buffer, i image.Image) error { return jpeg.Encode(b, i, nil) }, 40, 30)
	pngb := encoded(t, func(b *bytes.Buffer, i image.Image) error { return png.Encode(b, i) }, 40, 30)

	info, err := CheckUpload(jpg, Limits{MaxBytes: 1 << 20, MaxPixels: 40 * 30})
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != FormatNameJPG || info.Width != 40 || info.Height != 30 || info.Bytes != len(jpg) {
		t.Errorf("info = %+v", info)
	}
	if _, err := CheckUpload(pngb, Limits{}); err != nil {
		t.Errorf("png with no limits: %v", err)
	}

	tests := []struct {
		name string
		data []byte
		lim  Limits
		want error
	}{
		{"too many bytes", jpg, Limits{MaxBytes: len(jpg) - 1}, ErrUploadTooLarge},
		{"too many pixels", jpg, Limits{MaxPixels: 40*30 - 1}, ErrUploadTooManyPixels},
		{"huge declared size", pngHeader(100_000, 100_000), Limits{MaxPixels: 60_000_000}, ErrUploadTooManyPixels},
		{"not an image", []byte("GIF? no, text"), Limits{}, ErrUploadNotAnImage},
		{"empty", nil, Limits{}, ErrUploadNotAnImage},
		{"format not accepted", pngb, Limits{Formats: []string{FormatNameJPG}}, ErrUploadNotAnImage},
		{"zero width", pngHeader(0, 10), Limits{}, ErrUploadNotAnImage},
	}
	for _, tt := range tests {
		if _, err := CheckUpload(tt.data, tt.lim); !errors.Is(err, tt.want) {
			t.Errorf("%s: err = %v, want %v", tt.name, err, tt.want)
		}
	}
}
