package receiptpdf

import (
	"bytes"
	"image"
	"image/jpeg"
	"strings"
	"testing"
	"time"
)

func TestAmounts(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{Amount(2000000, "IDR"), "IDR 20,000"},
		{Amount(250, "USD"), "USD 2.50"},
		{Amount(123456705, "USD"), "USD 1,234,567.05"},
		{Amount(0, "EUR"), "EUR 0"},
		{each(12500000, 12, "IDR"), "IDR 10,416.67"},
		{each(12500000, 10, "IDR"), "IDR 12,500"},
		{each(250, 100, "USD"), "USD 0.025"},
		{each(50, 1, "USD"), "USD 0.50"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q, want %q", tc.got, tc.want)
		}
	}
}

func TestPrintable(t *testing.T) {
	for in, want := range map[string]string{"10kΩ ±5% µF": "10kΩ ±5% µF", "Điện tử": "Điện tử", "電子 🔧": "?? ?", "a\r\nb\tc": "a\nb c"} {
		if got := printable(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestWrite(t *testing.T) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 60, 200)), nil); err != nil {
		t.Fatal(err)
	}
	cost, total := int64(100), int64(5000)
	r := Receipt{Workshop: "Bench", BoughtOn: time.Now(), Currency: "IDR", Total: &total, Unpriced: 1, ExportedAt: time.Now(),
		Note: strings.Repeat("A long note. ", 150), NotIncluded: []string{"invoice.pdf"}, Photos: []Photo{{"a.jpg", jpg.Bytes()}, {"b.jpg", jpg.Bytes()}}}
	for range 50 { // the most a receipt can list, over several pages
		r.Lines = append(r.Lines, Line{strings.Repeat("Resistor 10k ", 12), 10000, &cost}, Line{"Unbroken" + strings.Repeat("X", 190), 1, nil})
	}
	out, err := Write(r)
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("%v, %d bytes", err, len(out))
	}
	if _, err := Write(Receipt{BoughtOn: time.Now(), ExportedAt: time.Now()}); err != nil { // nothing but the day
		t.Error(err)
	}
	if _, err := Write(Receipt{Photos: []Photo{{"x", []byte("not a jpeg")}}}); err == nil {
		t.Error("a broken photo is not reported")
	}
}
