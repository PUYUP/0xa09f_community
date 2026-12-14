package imaging

import (
	"bytes"
	"image"
	"image/jpeg"

	"golang.org/x/image/draw"
)

// Limits for asset photos.
const (
	MaxPhotoBytes  = 15 << 20 // 15 MB: a full-size phone photo
	maxPhotoPixels = 60_000_000
	minPhotoSide   = 64
	PhotoMaxSide   = 2048 // the large image
	ThumbMaxSide   = 640  // list and gallery thumbnails
	photoQuality   = 82
	thumbQuality   = 78
)

// Photo is a processed upload: a large image and a thumbnail, both JPEG.
type Photo struct {
	Large, Thumb  []byte
	Width, Height int // of the large image
}

// ProcessPhoto checks an uploaded photo and returns a large JPEG (longest side
// at most PhotoMaxSide) and a thumbnail (ThumbMaxSide). Like Logo:
//
//   - the real format comes from the bytes (PNG, JPEG or WebP only);
//   - dimensions are checked before decoding (no decompression bombs);
//   - re-encoding drops all metadata, including the GPS location phones add.
//
// The EXIF orientation of phone photos is applied first, so a photo taken
// in portrait does not end up lying on its side once its metadata is gone.
func ProcessPhoto(data []byte) (Photo, error) {
	if len(data) > MaxPhotoBytes {
		return Photo{}, ErrTooLarge
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || !allowedFormats[format] {
		return Photo{}, ErrNotAnImage
	}
	if cfg.Width*cfg.Height > maxPhotoPixels {
		return Photo{}, ErrTooLarge
	}
	if cfg.Width < minPhotoSide || cfg.Height < minPhotoSide {
		return Photo{}, ErrPhotoTooSmall
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Photo{}, ErrNotAnImage
	}
	if format == "jpeg" {
		src = applyOrientation(src, exifOrientation(data))
	}
	large := fit(src, PhotoMaxSide)
	thumb := fit(large, ThumbMaxSide)
	lb, err := encodeJPEG(large, photoQuality)
	if err != nil {
		return Photo{}, err
	}
	tb, err := encodeJPEG(thumb, thumbQuality)
	if err != nil {
		return Photo{}, err
	}
	return Photo{Large: lb, Thumb: tb, Width: large.Bounds().Dx(), Height: large.Bounds().Dy()}, nil
}

// fit scales an image down so its longest side is at most max (never up).
func fit(src image.Image, max int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return src
	}
	if w >= h {
		h, w = h*max/w, max
	} else {
		w, h = w*max/h, max
	}
	dst := image.NewRGBA(image.Rect(0, 0, max1(w), max1(h)))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

func max1(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
