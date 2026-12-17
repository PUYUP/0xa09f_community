package imaging

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func solid(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 120, 255})
		}
	}
	return img
}

// jpegWithEXIF returns a JPEG carrying an EXIF Orientation tag and some
// fake GPS text, like a phone photo.
func jpegWithEXIF(w, h, orientation int) []byte {
	var raw bytes.Buffer
	_ = jpeg.Encode(&raw, solid(w, h), nil)
	tiff := []byte("II*\x00\x08\x00\x00\x00") // little-endian, first IFD at 8
	ifd := make([]byte, 2+12+4)
	binary.LittleEndian.PutUint16(ifd[0:], 1)      // one entry
	binary.LittleEndian.PutUint16(ifd[2:], 0x0112) // Orientation
	binary.LittleEndian.PutUint16(ifd[4:], 3)      // SHORT
	binary.LittleEndian.PutUint32(ifd[6:], 1)      // count
	binary.LittleEndian.PutUint16(ifd[10:], uint16(orientation))
	payload := append([]byte("Exif\x00\x00"), append(tiff, append(ifd, []byte("GPS 52.37N 4.89E")...)...)...)
	seg := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(payload)+2))
	b := raw.Bytes()
	return append(append(append([]byte{}, b[:2]...), append(seg, payload...)...), b[2:]...)
}

func TestProcessPhotoOrientationAndMetadata(t *testing.T) {
	in := jpegWithEXIF(200, 100, 6) // stored landscape, shown portrait
	if got := exifOrientation(in); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
	p, err := ProcessPhoto(in)
	if err != nil {
		t.Fatal(err)
	}
	if p.Width != 100 || p.Height != 200 {
		t.Errorf("size = %dx%d, want 100x200 (rotated upright)", p.Width, p.Height)
	}
	for _, out := range [][]byte{p.Large, p.Thumb} {
		if bytes.Contains(out, []byte("Exif")) || bytes.Contains(out, []byte("GPS")) {
			t.Error("metadata survived re-encoding")
		}
		if _, f, err := image.DecodeConfig(bytes.NewReader(out)); err != nil || f != "jpeg" {
			t.Errorf("output is not a JPEG: %v %q", err, f)
		}
	}
}

func TestProcessPhotoSizes(t *testing.T) {
	var big bytes.Buffer
	_ = png.Encode(&big, solid(3000, 1500))
	p, err := ProcessPhoto(big.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if p.Width != PhotoMaxSide || p.Height != PhotoMaxSide/2 {
		t.Errorf("large = %dx%d, want %dx%d", p.Width, p.Height, PhotoMaxSide, PhotoMaxSide/2)
	}
	cfg, _, _ := image.DecodeConfig(bytes.NewReader(p.Thumb))
	if cfg.Width != ThumbMaxSide {
		t.Errorf("thumb width = %d, want %d", cfg.Width, ThumbMaxSide)
	}
	for name, f := range map[string]struct {
		data []byte
		want int
	}{"medium": {p.Medium, MediumMaxSide}, "small": {p.Small, SmallMaxSide}} {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(f.data))
		if err != nil || cfg.Width != f.want || cfg.Height != f.want/2 {
			t.Errorf("%s = %dx%d (%v), want %dx%d", name, cfg.Width, cfg.Height, err, f.want, f.want/2)
		}
	}

	var small bytes.Buffer
	_ = png.Encode(&small, solid(300, 200))
	p, _ = ProcessPhoto(small.Bytes())
	if p.Width != 300 || p.Height != 200 {
		t.Errorf("small photo was resized: %dx%d", p.Width, p.Height)
	}
}

func TestProcessPhotoRefuses(t *testing.T) {
	if _, err := ProcessPhoto([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)); err != ErrNotAnImage {
		t.Errorf("SVG: %v", err)
	}
	var tiny bytes.Buffer
	_ = png.Encode(&tiny, solid(20, 20))
	if _, err := ProcessPhoto(tiny.Bytes()); err != ErrPhotoTooSmall {
		t.Errorf("tiny: %v", err)
	}
	if _, err := ProcessPhoto(make([]byte, MaxPhotoBytes+1)); err != ErrTooLarge {
		t.Errorf("huge: %v", err)
	}
}

func TestApplyOrientationAll(t *testing.T) {
	for o := 1; o <= 8; o++ {
		got := applyOrientation(solid(4, 2), o).Bounds()
		want := image.Rect(0, 0, 4, 2)
		if o >= 5 {
			want = image.Rect(0, 0, 2, 4)
		}
		if got != want {
			t.Errorf("orientation %d: %v, want %v", o, got, want)
		}
	}
}

func TestVariantKeys(t *testing.T) {
	got := VariantKeys("posts/2/8e6372ff-thumb.jpg")
	if len(got) != 2 || got[0] != "posts/2/8e6372ff-md.jpg" || got[1] != "posts/2/8e6372ff-sm.jpg" {
		t.Errorf("VariantKeys = %v", got)
	}
	for _, k := range []string{"posts/2/8e6372ff.jpg", "-thumb.jpg", "logos/a.png", ""} {
		if v := VariantKeys(k); v != nil {
			t.Errorf("VariantKeys(%q) = %v, want none", k, v)
		}
	}
}

func TestSceneKey(t *testing.T) {
	for in, want := range map[string]string{
		"logs/12/ab12cd34.jpg":       "logs/12/ab12cd34.excalidraw",
		"logs/w3/ab12cd34.jpg":       "logs/w3/ab12cd34.excalidraw",
		"logs/12/ab12cd34-thumb.jpg": "",
		"logs/12/ab12cd34-md.jpg":    "",
		"logs/12/ab12cd34-sm.jpg":    "",
		"workshops/1/logo-ab.png":    "",
		"tmp/log-photo/1/abc.jpg":    "",
		".jpg":                       "",
	} {
		if got := SceneKey(in); got != want {
			t.Errorf("SceneKey(%q) = %q, want %q", in, got, want)
		}
	}
}
