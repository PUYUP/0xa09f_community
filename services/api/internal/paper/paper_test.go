package paper

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	"a09f/api/internal/qty"
	"a09f/api/internal/richtext"
)

func TestAmounts(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{Amount(2000000, "IDR"), "IDR 20,000"},
		{Amount(250, "USD"), "USD 2.50"},
		{Amount(123456705, "USD"), "USD 1,234,567.05"},
		{Amount(0, "EUR"), "EUR 0"},
		{Amount(-1550, "USD"), "USD -15.50"},
		{each(12500000, qty.Of(12), "IDR"), "IDR 10,416.67"},
		{each(12500000, qty.Of(10), "IDR"), "IDR 12,500"},
		{each(250, qty.Of(100), "USD"), "USD 0.025"},
		{each(50, qty.Of(1), "USD"), "USD 0.50"},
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
	if got := printable("✓ ok\t✗ not ☐"); got != "√ ok × not ○" {
		t.Errorf("%q", got)
	}
}

func TestQuantity(t *testing.T) {
	for _, c := range []struct {
		n          qty.Qty
		unit, want string
	}{{qty.Of(2), "pcs", "2"}, {3500, "L", "3.5 L"}, {qty.Of(1200), "", "1,200"}, {1234500, "m", "1,234.5 m"}, {500, "floz", "0.5 fl oz"}} {
		if got := quantity(c.n, c.unit); got != c.want {
			t.Errorf("%v %s: %q, want %q", c.n, c.unit, got, c.want)
		}
	}
	if got := each(4900, 3500, "USD"); got != "USD 14" { // 49.00 for 3.5 L
		t.Errorf("each: %q", got)
	}
	if v := (InvoiceLine{Quantity: 2250, UnitPrice: 5000}).amount(); v != 11250 {
		t.Errorf("2.25 h at 50.00 = %d", v)
	}
}

func TestWriteReceipt(t *testing.T) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 60, 200)), nil); err != nil {
		t.Fatal(err)
	}
	cost, total := int64(100), int64(5000)
	r := Receipt{Workshop: "Bench", BoughtOn: time.Now(), Currency: "IDR", Total: &total, Unpriced: 1, ExportedAt: time.Now(),
		Note: strings.Repeat("A long note. ", 150), NotIncluded: []string{"invoice.pdf"}, Photos: []Photo{{"a.jpg", jpg.Bytes()}, {"b.jpg", jpg.Bytes()}}}
	for range 50 { // the most a receipt can list, over several pages
		r.Lines = append(r.Lines, Line{strings.Repeat("Resistor 10k ", 12), qty.Of(10000), "", &cost}, Line{"Unbroken" + strings.Repeat("X", 190), 3500, "L", nil})
	}
	out, err := WriteReceipt(r)
	if err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("%v, %d bytes", err, len(out))
	}
	if _, err := WriteReceipt(Receipt{BoughtOn: time.Now(), ExportedAt: time.Now()}); err != nil { // nothing but the day
		t.Error(err)
	}
	if _, err := WriteReceipt(Receipt{Photos: []Photo{{"x", []byte("not a jpeg")}}}); err == nil {
		t.Error("a broken photo is not reported")
	}
}

func TestWriteInvoice(t *testing.T) {
	var logo bytes.Buffer
	if err := png.Encode(&logo, image.NewNRGBA(image.Rect(0, 0, 64, 64))); err != nil {
		t.Fatal(err)
	}
	if printable("−") != "−" {
		t.Error("the font has no minus sign")
	}
	paid := time.Now()
	v := Invoice{Number: "INV-0001", Workshop: strings.Repeat("Vintage bench ", 8), LogoPNG: logo.Bytes(), IssuedOn: paid, PaidOn: &paid, Customer: "Budi",
		Address: strings.Repeat("Jalan Panjang 1\n", 10), Item: strings.Repeat("Philips ", 30), Currency: "IDR", Discount: 5, Note: "Thank you", ExportedAt: paid}
	for range 40 {
		v.Work = append(v.Work, InvoiceLine{strings.Repeat("Recapping ", 18), 2250, "h", 100})
		v.Parts = append(v.Parts, InvoiceLine{"EL84", qty.Of(10000), "", 10_000_000_000})
	}
	for _, l := range [][]byte{logo.Bytes(), nil, []byte("not a picture")} { // a broken logo is left out
		v.LogoPNG = l
		if out, err := WriteInvoice(v); err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
			t.Errorf("%v, %d bytes", err, len(out))
		}
	}
	until := paid.AddDate(1, 0, 0)
	v.WarrantyUntil, v.WarrantyNote = &until, strings.Repeat("The parts that were fitted. ", 15)
	e := Invoice{Estimate: true, Number: "EST-0001", Workshop: "Bench", IssuedOn: paid, ValidUntil: &until, Customer: "Budi", Item: "Radio", Currency: "IDR", Work: v.Work[:2], Parts: v.Parts[:1]}
	yes, no, short := e, e, e
	yes.ApprovedOn, no.RefusedOn, short.ValidUntil = &paid, &paid, nil
	for name, i := range map[string]Invoice{"warranty": v, "estimate": e, "approved": yes, "refused": no, "no last day": short} {
		if out, err := WriteInvoice(i); err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
			t.Errorf("%s: %v, %d bytes", name, err, len(out))
		}
	}
}

func TestWriteHistory(t *testing.T) {
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewNRGBA(image.Rect(0, 0, 640, 480)), nil); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	long := strings.Repeat("The speaker cone was torn and the previous repair used the wrong glue. ", 60)
	h := History{Private: true, Workshop: strings.Repeat("Bench ", 30), Name: strings.Repeat("Marantz 2270 ", 8), Make: "Marantz · 2270", Link: "a09f.com/w/bench/repairs/1", Cover: &Photo{JPEG: photo.Bytes()},
		Facts: []Fact{{"Status", "Done, fixed"}}, About: richtext.Parse(long), Summary: []Fact{{"Symptom", long}, {"Cause", ""}}, Only: []Fact{{"Owner", "Budi\nJalan Mawar 1"}},
		Jobs:  []HistoryJob{{Name: "Power supply", About: "Done", Tasks: []HistoryTask{{"Recap", true}, {"Measure", false}}}},
		Costs: []Fact{{"Materials", "USD 5"}, {"Total", "USD 5"}}, Spent: []HistoryCost{{"Jun 3, 2019", "Solder", "Shop X", "USD 5"}}, Bills: []Fact{{"INV-0001", "USD 90"}}, Documents: []string{"Service manual"}, Missing: "Photos that could not be read: 1.", ExportedAt: now}
	body := "## Found\n" + long + "\n- **C12** dry, see [this](https://example.com)\n1. one\n> quoted\n```\n00 01\n\t02\n```"
	for i := range 30 {
		e := HistoryEntry{Day: now, Title: "Step", About: "Budi · 2 h", Body: richtext.Parse(body), Lines: []Fact{{"Fitted", long[:300]}}}
		for range i % 4 {
			e.Photos = append(e.Photos, Photo{Name: long[:200], JPEG: photo.Bytes()}, Photo{Name: "broken", JPEG: []byte("not a photo")})
		}
		h.Entries = append(h.Entries, e)
		h.Parts = append(h.Parts, HistoryPart{"Dec 31, 2026", "EL84", "2", long[:120], ""})
	}
	sheet := HistorySheet{Name: "Rails", About: "Dec 31, 2026", Columns: [2]string{"Before", "After"}}
	checks := HistoryChecks{Name: "Safe to power up"}
	for range 60 {
		sheet.Rows = append(sheet.Rows, HistoryReading{What: "+5 V", Limits: "4.75 to 5.25 V", Before: "4.2 V", After: "5.02 V", BeforeOut: true})
		checks.Items = append(checks.Items, HistoryCheck{"Power off", long[:150], "Pass", long}) // a cell longer than a page is cut
	}
	h.Sheets, h.Checks = []HistorySheet{sheet}, []HistoryChecks{checks}
	h.Original = [][]string{{"Front bumper", "New, after the original (NB)", "2026", long[:200]}}
	h.Bags = [][]string{{"12", long[:150], "4 bolts: M8", "Shelf B", "Reuse"}}
	h.Sent = [][]string{{"Dec 31, 2026", "Chrome shop", "Chrome plating", long[:300]}}
	for name, h := range map[string]History{"all of it": h, "nothing yet": {Name: "Amp", ExportedAt: now}} {
		if out, err := WriteHistory(h); err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
			t.Errorf("%s: %v, %d bytes", name, err, len(out))
		}
	}
}
