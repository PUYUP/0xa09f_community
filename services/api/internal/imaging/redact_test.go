package imaging

import (
	"bytes"
	"errors"
	"image"
	"math"
	"testing"
)

func decoded(t *testing.T, raw []byte) image.Image {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// dark: what hides a part, give or take what JPEG does to it.
func dark(img image.Image, x, y int) bool {
	r, g, b, _ := img.At(x, y).RGBA()
	return r>>8 < 0x50 && g>>8 < 0x50 && b>>8 < 0x50
}

func TestRedactHidesThePartInEverySize(t *testing.T) {
	photo, err := ProcessPhoto(encode(t, picture(1600, 1200), "jpeg"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Redact(photo.Large, []Area{{X: 0.1, Y: 0.1, W: 0.2, H: 0.1}, {X: 0.9, Y: 0.9, W: 0.5, H: 0.5}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Width != 1600 || out.Height != 1200 {
		t.Fatalf("size %d×%d", out.Width, out.Height)
	}
	for name, raw := range map[string][]byte{"large": out.Large, "medium": out.Medium, "thumb": out.Thumb, "small": out.Small} {
		img := decoded(t, raw)
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		at := func(x, y float64) bool { return dark(img, int(x*float64(w)), int(y*float64(h))) }
		for _, p := range [][2]float64{{0.11, 0.11}, {0.2, 0.15}, {0.29, 0.19}, {0.95, 0.95}, {0.995, 0.995}} {
			if !at(p[0], p[1]) {
				t.Errorf("%s: %v is still to be seen", name, p)
			}
		}
		for _, p := range [][2]float64{{0.05, 0.05}, {0.35, 0.15}, {0.2, 0.3}, {0.8, 0.8}} {
			if at(p[0], p[1]) {
				t.Errorf("%s: %v was hidden too", name, p)
			}
		}
	}
}

func TestRedactRefusesWhatIsNoPart(t *testing.T) {
	photo, err := ProcessPhoto(encode(t, picture(200, 200), "png"))
	if err != nil {
		t.Fatal(err)
	}
	many := make([]Area, MaxAreas+1)
	for i := range many {
		many[i] = Area{W: 1, H: 1}
	}
	for name, areas := range map[string][]Area{
		"none": {}, "too many": many, "no width": {{H: 1}}, "off the photo": {{X: 1.2, W: 0.1, H: 0.1}}, "before it": {{X: -0.5, W: 0.2, H: 0.1}},
		"not a number": {{X: math.NaN(), W: 1, H: 1}}, "one good, one not": {{W: 1, H: 1}, {W: -1, H: 1}},
	} {
		if _, err := Redact(photo.Large, areas); !errors.Is(err, ErrArea) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Redact([]byte("not a picture"), []Area{{W: 1, H: 1}}); !errors.Is(err, ErrNotAnImage) {
		t.Errorf("no picture: %v", err)
	}
}
