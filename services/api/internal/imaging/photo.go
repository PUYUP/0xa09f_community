package imaging

import (
	"bytes"
	"image"
	"image/jpeg"
	"strings"

	"golang.org/x/image/draw"
)

// Limits for asset photos.
const (
	MaxPhotoBytes  = 15 << 20 // 15 MB: a full-size phone photo
	maxPhotoPixels = 60_000_000
	minPhotoSide   = 64
	PhotoMaxSide   = 2048 // the large image
	MediumMaxSide  = 1280 // a photo across a phone screen
	ThumbMaxSide   = 640  // list and gallery thumbnails
	SmallMaxSide   = 320  // covers, avatars of items, grid cells on phones
	photoQuality   = 82
	thumbQuality   = 78
)

// Photo is a processed upload, all JPEG: the large image, a medium one and
// two thumbnails, so pages can pick the size they show (srcset).
type Photo struct {
	Large, Medium, Thumb, Small []byte
	Width, Height               int // of the large image
}

// The sizes sit next to the thumbnail in storage, named after it:
// <base>.jpg, <base>-md.jpg, <base>-thumb.jpg, <base>-sm.jpg. The database
// keeps only the large and thumbnail keys; the others follow from them.
const thumbSuffix = "-thumb.jpg"

// VariantKeys returns the medium and small keys for a thumbnail key, or
// nothing when the key does not follow the naming.
func VariantKeys(thumbKey string) []string {
	base, ok := strings.CutSuffix(thumbKey, thumbSuffix)
	if !ok || base == "" {
		return nil
	}
	return []string{base + "-md.jpg", base + "-sm.jpg"}
}

// SceneKey is where a drawing's scene (Excalidraw JSON, to edit it again) is
// kept beside its photo: "logs/1/ab12.jpg" -> "logs/1/ab12.excalidraw". Empty
// for a key that is not a stored photo's (a thumbnail, a variant, a logo).
func SceneKey(photoKey string) string {
	base, ok := strings.CutSuffix(photoKey, ".jpg")
	if !ok || base == "" || strings.HasSuffix(base, "-thumb") || strings.HasSuffix(base, "-md") || strings.HasSuffix(base, "-sm") || strings.HasPrefix(photoKey, "tmp/") {
		return ""
	}
	return base + ".excalidraw"
}

// MaxSceneBytes: a drawing's scene, photos drawn on included.
const MaxSceneBytes = 25 << 20

// Variants makes the medium and small images from the large one (an
// existing photo's, for the backfill).
func Variants(large image.Image) (medium, small []byte, err error) {
	if medium, err = encodeJPEG(fit(large, MediumMaxSide), photoQuality); err != nil {
		return nil, nil, err
	}
	small, err = encodeJPEG(fit(large, SmallMaxSide), thumbQuality)
	return medium, small, err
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
	return sizes(fit(src, PhotoMaxSide))
}

// sizes makes a photo's files from its large picture.
func sizes(large image.Image) (Photo, error) {
	thumb := fit(large, ThumbMaxSide)
	lb, err := encodeJPEG(large, photoQuality)
	if err != nil {
		return Photo{}, err
	}
	tb, err := encodeJPEG(thumb, thumbQuality)
	if err != nil {
		return Photo{}, err
	}
	mb, sb, err := Variants(large)
	if err != nil {
		return Photo{}, err
	}
	return Photo{Large: lb, Medium: mb, Thumb: tb, Small: sb, Width: large.Bounds().Dx(), Height: large.Bounds().Dy()}, nil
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
