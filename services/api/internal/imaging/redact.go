package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
)

// Area is a part of a photo, as fractions of its width and height (0 to 1)
// from the top left.
type Area struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// MaxAreas is how many parts of a photo can be hidden at once.
const MaxAreas = 20

// ErrArea: an area that is no area of the photo.
var ErrArea = errors.New("that part is not on the photo")

// hidden is what covers a part: one flat color. Blurring or pixelating can be
// undone for something as regular as a number plate.
var hidden = color.RGBA{0x22, 0x26, 0x2b, 0xff}

// valid: on the photo, and not so thin that it covers nothing.
func (a Area) valid() bool {
	for _, v := range []float64{a.X, a.Y, a.W, a.H} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return a.W > 0 && a.H > 0 && a.X < 1 && a.Y < 1 && a.X+a.W > 0 && a.Y+a.H > 0
}

// Redact paints over parts of a stored photo and makes its files again, all
// sizes from the painted picture: what was there is in none of them.
func Redact(large []byte, areas []Area) (Photo, error) {
	if len(areas) == 0 || len(areas) > MaxAreas {
		return Photo{}, ErrArea
	}
	src, err := jpeg.Decode(bytes.NewReader(large))
	if err != nil {
		return Photo{}, ErrNotAnImage
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	w, h := float64(b.Dx()), float64(b.Dy())
	for _, a := range areas {
		if !a.valid() {
			return Photo{}, ErrArea
		}
		// Whole pixels, outwards, and one more: an edge is not left half seen.
		r := image.Rect(int(math.Floor(a.X*w))-1, int(math.Floor(a.Y*h))-1, int(math.Ceil((a.X+a.W)*w))+1, int(math.Ceil((a.Y+a.H)*h))+1)
		draw.Draw(dst, r.Intersect(dst.Bounds()), image.NewUniform(hidden), image.Point{}, draw.Src)
	}
	return sizes(dst)
}
