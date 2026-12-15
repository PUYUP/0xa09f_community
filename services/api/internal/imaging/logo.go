// Package imaging turns uploaded pictures into safe, predictable files.
// Everything is pure Go (no libvips), so it builds anywhere.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"path"
	"strings"

	// Decoders for the formats members may upload.
	_ "golang.org/x/image/webp"
	_ "image/jpeg"

	"golang.org/x/image/draw"
)

// LogoSize is the side of every stored workshop logo, in pixels. Logos are
// shown at most 128 CSS px, so 256 stays sharp on high-density screens.
const LogoSize = 256

// Limits that protect the server from huge or tiny files.
const (
	MaxLogoBytes  = 5 << 20 // 5 MB
	maxLogoPixels = 40_000_000
	minLogoSide   = 32
)

var (
	ErrNotAnImage    = errors.New("the file is not a PNG, JPEG or WebP image")
	ErrTooLarge      = errors.New("the image is too large")
	ErrTooSmall      = fmt.Errorf("the image must be at least %d×%d pixels", minLogoSide, minLogoSide)
	ErrPhotoTooSmall = fmt.Errorf("the photo must be at least %d×%d pixels", minPhotoSide, minPhotoSide)
	allowedFormats   = map[string]bool{"png": true, "jpeg": true, "webp": true}
)

// Logo checks an uploaded image and returns a square PNG of LogoSize×LogoSize.
//
//   - The real format is read from the bytes, not trusted from the browser.
//     SVG and everything else is refused (SVG can carry scripts).
//   - Dimensions are checked before decoding, so a small file that would
//     expand into a gigantic bitmap is refused cheaply.
//   - The image is centre-cropped to a square and scaled.
//   - Re-encoding drops all metadata (EXIF, GPS location, camera details).
func Logo(data []byte) ([]byte, error) {
	if len(data) > MaxLogoBytes {
		return nil, ErrTooLarge
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !allowedFormats[format] {
		return nil, ErrNotAnImage
	}
	if cfg.Width*cfg.Height > maxLogoPixels {
		return nil, ErrTooLarge
	}
	if cfg.Width < minLogoSide || cfg.Height < minLogoSide {
		return nil, ErrTooSmall
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotAnImage
	}

	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	crop := image.Rect(0, 0, side, side).Add(image.Pt(
		b.Min.X+(b.Dx()-side)/2,
		b.Min.Y+(b.Dy()-side)/2,
	))

	dst := image.NewNRGBA(image.Rect(0, 0, LogoSize, LogoSize))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, draw.Src, nil)

	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// LogoSmallSize is the second size of a logo, for the 40-48px places
// (headers, lists); the LogoSize one is for the 80px workshop header.
const LogoSmallSize = 128

// LogoSmallKey names the small logo (or profile photo) after the stored one:
// workshops/1/logo-ab12.png -> workshops/1/logo-ab12-sm.png,
// profiles/1/avatar-ab12.png -> profiles/1/avatar-ab12-sm.png. It returns ""
// for a key that is neither (or is already the small one).
func LogoSmallKey(key string) string {
	base, ok := strings.CutSuffix(key, ".png")
	name := path.Base(base)
	if !ok || !(strings.HasPrefix(name, "logo-") || strings.HasPrefix(name, "avatar-")) || strings.HasSuffix(base, "-sm") {
		return ""
	}
	return base + "-sm.png"
}

// LogoSmall scales a logo made by Logo down to LogoSmallSize.
func LogoSmall(logo []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(logo))
	if err != nil {
		return nil, ErrNotAnImage
	}
	dst := image.NewNRGBA(image.Rect(0, 0, LogoSmallSize, LogoSmallSize))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
