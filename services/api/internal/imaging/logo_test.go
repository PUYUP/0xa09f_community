package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// picture builds a w×h image: left half red, right half blue.
func picture(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{R: 255, A: 255}
			if x >= w/2 {
				c = color.NRGBA{B: 255, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func encode(t *testing.T, img image.Image, format string) []byte {
	t.Helper()
	var b bytes.Buffer
	var err error
	if format == "png" {
		err = png.Encode(&b, img)
	} else {
		err = jpeg.Encode(&b, img, &jpeg.Options{Quality: 95})
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestLogoMakesASquarePNG(t *testing.T) {
	for _, tc := range []struct {
		name   string
		w, h   int
		format string
	}{
		{"wide jpeg", 1200, 600, "jpeg"},
		{"tall png", 300, 900, "png"},
		{"small square", 64, 64, "png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := Logo(encode(t, picture(tc.w, tc.h), tc.format))
			if err != nil {
				t.Fatal(err)
			}
			img, format, err := image.Decode(bytes.NewReader(out))
			if err != nil || format != "png" {
				t.Fatalf("output is not a PNG: %v %s", err, format)
			}
			if b := img.Bounds(); b.Dx() != LogoSize || b.Dy() != LogoSize {
				t.Fatalf("got %dx%d, want %dx%d", b.Dx(), b.Dy(), LogoSize, LogoSize)
			}
		})
	}
}

func TestLogoCropsTheCentre(t *testing.T) {
	// 3:1 wide picture: the centre square straddles red and blue halves, so
	// the left edge of the result is red and the right edge blue.
	out, err := Logo(encode(t, picture(900, 300), "png"))
	if err != nil {
		t.Fatal(err)
	}
	img, _ := png.Decode(bytes.NewReader(out))
	l := color.NRGBAModel.Convert(img.At(5, LogoSize/2)).(color.NRGBA)
	r := color.NRGBAModel.Convert(img.At(LogoSize-5, LogoSize/2)).(color.NRGBA)
	if l.R < 200 || r.B < 200 {
		t.Fatalf("centre crop looks wrong: left %v right %v", l, r)
	}
}

func TestLogoRefusesBadInput(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	cases := map[string]struct {
		data []byte
		want error
	}{
		"svg":            {svg, ErrNotAnImage},
		"text":           {[]byte("hello"), ErrNotAnImage},
		"truncated png":  {encode(t, picture(100, 100), "png")[:60], ErrNotAnImage},
		"too small":      {encode(t, picture(16, 16), "png"), ErrTooSmall},
		"too many bytes": {make([]byte, MaxLogoBytes+1), ErrTooLarge},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Logo(c.data); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

// A tiny file that claims enormous dimensions must be refused before it is
// decoded (decompression bomb).
func TestLogoRefusesDecompressionBomb(t *testing.T) {
	data := encode(t, picture(40, 40), "png")
	// Patch the IHDR width/height (bytes 16..23) to 20000×20000.
	bomb := append([]byte{}, data...)
	for i, v := range []byte{0, 0, 0x4e, 0x20, 0, 0, 0x4e, 0x20} {
		bomb[16+i] = v
	}
	// Recompute the IHDR checksum so the header itself is valid.
	binary.BigEndian.PutUint32(bomb[29:33], crc32.ChecksumIEEE(bomb[12:29]))
	if _, err := Logo(bomb); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
}

func TestLogoSmall(t *testing.T) {
	var src bytes.Buffer
	_ = png.Encode(&src, solid(400, 300))
	logo, err := Logo(src.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	small, err := LogoSmall(logo)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(small))
	if err != nil || format != "png" || cfg.Width != LogoSmallSize || cfg.Height != LogoSmallSize {
		t.Fatalf("small logo = %s %dx%d (%v)", format, cfg.Width, cfg.Height, err)
	}
	if len(small) >= len(logo) {
		t.Errorf("small logo (%d bytes) is not smaller than the logo (%d)", len(small), len(logo))
	}
}

func TestLogoSmallKey(t *testing.T) {
	cases := map[string]string{
		"workshops/1/logo-ab12.png":     "workshops/1/logo-ab12-sm.png",
		"workshops/1/logo-ab12-sm.png":  "",
		"posts/2/8e63-thumb.jpg":        "",
		"workshops/1/other.png":         "",
		"profiles/7/avatar-cd34.png":    "profiles/7/avatar-cd34-sm.png",
		"profiles/7/avatar-cd34-sm.png": "",
	}
	for in, want := range cases {
		if got := LogoSmallKey(in); got != want {
			t.Errorf("LogoSmallKey(%q) = %q, want %q", in, got, want)
		}
	}
}
