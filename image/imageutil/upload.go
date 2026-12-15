package imageutil

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // register GIF for DecodeConfig
	_ "image/jpeg" // register JPEG for DecodeConfig
	_ "image/png"  // register PNG for DecodeConfig
	"slices"

	_ "golang.org/x/image/webp" // register WebP for DecodeConfig
)

// Errors returned by CheckUpload. Callers map them to their own responses.
var (
	ErrUploadTooLarge      = errors.New("imageutil: file is larger than the limit")
	ErrUploadNotAnImage    = errors.New("imageutil: file is not an accepted image")
	ErrUploadTooManyPixels = errors.New("imageutil: image has more pixels than the limit")
)

// UploadFormats are the formats CheckUpload accepts when Limits.Formats is
// empty, as image.DecodeConfig names them.
var UploadFormats = []string{FormatNameJPG, FormatNamePNG, FormatNameWEBP, "gif"}

// Limits is a caller's policy for accepting an image file.
type Limits struct {
	// MaxBytes is the largest file accepted; zero or less means no limit.
	MaxBytes int
	// MaxPixels is the largest width times height accepted, read from the
	// header before decoding; zero or less means no limit.
	MaxPixels int
	// Formats are the accepted formats, as image.DecodeConfig names them;
	// empty means UploadFormats.
	Formats []string
}

// UploadInfo is what CheckUpload learned from a file's header.
type UploadInfo struct {
	Format string // as image.DecodeConfig names it: "jpeg", "png", "webp", "gif"
	Width  int    // as stored; a JPEG's EXIF orientation may swap it with Height
	Height int
	Bytes  int
}

// CheckUpload checks an image file against lim without decoding its pixels: its
// size in bytes, its format by content (not by name or declared type), and its
// width times height from the header. Call it before decoding an upload, so a
// small file declaring a huge picture is refused before it uses memory. The
// error wraps ErrUploadTooLarge, ErrUploadNotAnImage or ErrUploadTooManyPixels.
func CheckUpload(data []byte, lim Limits) (UploadInfo, error) {
	info := UploadInfo{Bytes: len(data)}
	if lim.MaxBytes > 0 && len(data) > lim.MaxBytes {
		return info, fmt.Errorf("%w: %d bytes, limit %d", ErrUploadTooLarge, len(data), lim.MaxBytes)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return info, fmt.Errorf("%w: %w", ErrUploadNotAnImage, err)
	}
	formats := lim.Formats
	if len(formats) == 0 {
		formats = UploadFormats
	}
	if !slices.Contains(formats, format) {
		return info, fmt.Errorf("%w: format %s", ErrUploadNotAnImage, format)
	}
	info.Format, info.Width, info.Height = format, cfg.Width, cfg.Height
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return info, fmt.Errorf("%w: %dx%d", ErrUploadNotAnImage, cfg.Width, cfg.Height)
	}
	if lim.MaxPixels > 0 && cfg.Width*cfg.Height > lim.MaxPixels {
		return info, fmt.Errorf("%w: %dx%d, limit %d", ErrUploadTooManyPixels, cfg.Width, cfg.Height, lim.MaxPixels)
	}
	return info, nil
}
