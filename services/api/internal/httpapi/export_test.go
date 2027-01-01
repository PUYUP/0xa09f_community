package httpapi

import (
	"strings"
	"testing"
	"time"

	"a09f/api/internal/qty"
)

func TestExportNames(t *testing.T) {
	for in, want := range map[string]string{"Philips B5X42A": "philips-b5x42a", "  Ünïted / 2270! ": "n-ted-2270", "東京": "item-7", "": "item-7", strings.Repeat("ab ", 40): strings.Trim(strings.Repeat("ab-", 20), "-")} {
		if got := exportName(in, 7); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	names := fileNames{}
	got := []string{names.next("dump.bin"), names.next("dump.bin"), names.next("dump-2.bin"), names.next("dump.bin"), names.next("notes")}
	seen := map[string]bool{}
	for _, n := range got {
		if seen[n] {
			t.Errorf("%q twice: %v", n, got)
		}
		seen[n] = true
	}
}

// What someone wrote must not run in a spreadsheet; a negative reading stays a number.
func TestCell(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "@SUM(A1)": "'@SUM(A1)", "+cmd": "'+cmd", "-12.3": "-12.3", "-12,3": "-12,3", "+5": "+5", "-5 V": "'-5 V", "C12": "C12", "": ""} {
		if got := cell(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestPartAndLimitWords(t *testing.T) {
	for want, p := range map[string]logPart{
		"2× EL84 (new old stock) at V3, V4; taken out: EL84, worn": {PartName: "EL84", Quantity: qty.Of(2), Unit: "pcs", Origin: "nos", Place: "V3, V4", Removed: "EL84, worn"},
		"1.5 m of Wire, 0.5 mm²":                                   {PartName: "Wire", PartNumber: "0.5 mm²", Quantity: 1500, Unit: "m"},
		"Taken out: Cracked knob, at Front":                        {Removed: "Cracked knob", Place: "Front"},
		"1× Diode 1N4007":                                          {PartName: "Diode 1N4007", PartNumber: "1n4007", Quantity: qty.Of(1)},
		"1× Fuse":                                                  {PartName: "Fuse", Quantity: qty.Of(1)},
	} {
		if got := partWords(p); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	lo, hi := 4.75, 5.25
	for want, r := range map[string]readingRow{"4.75 to 5.25 V": {Min: &lo, Max: &hi, Unit: "V"}, "at least 4.75": {Min: &lo}, "up to 5.25 mV": {Max: &hi, Unit: "mV"}, "No ripple": {Expected: "No ripple"}, "": {Unit: "V"}} {
		if got := limitsWords(r); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	for m, want := range map[int64]string{45: "45 min", 120: "2 h", 150: "2 h 30 min"} {
		if got := timeWords(m); got != want {
			t.Errorf("%d: %q", m, got)
		}
	}
}

// The files of an export: each with its own name, by the day of the work.
func TestExported(t *testing.T) {
	on := time.Date(2026, 11, 3, 23, 0, 0, 0, time.UTC)
	docs := []documentResponse{{Title: "Service manual", IsFile: true, URL: "d1"}, {Title: "Forum", URL: "https://example.com"}, {Title: "Service/manual", IsFile: true, URL: "d2"}}
	h := itemHistory{Item: assetResponse{Photos: []assetPhotoResponse{{URL: "p"}}, Documents: &docs}, Log: []logEntryResponse{
		{ID: 1, WorkedAt: on, Photos: []logPhoto{{URL: "a"}, {URL: "b"}}, Attachments: []logAttachment{{Name: "rom dump.BIN", URL: "f"}, {Name: "rom dump.BIN", URL: "g"}}},
		{ID: 2, WorkedAt: on, Photos: []logPhoto{{URL: "c"}}}}}
	var got []string
	for _, f := range h.exported() {
		got = append(got, f.Path)
	}
	want := "photos/item-01.jpg photos/2026-11-03-01.jpg photos/2026-11-03-02.jpg files/2026-11-03-rom-dump.bin files/2026-11-03-rom-dump-2.bin photos/2026-11-03-03.jpg documents/Service-manual.pdf documents/Service-manual-2.pdf"
	if strings.Join(got, " ") != want {
		t.Errorf("\n got %s\nwant %s", strings.Join(got, " "), want)
	}
}
