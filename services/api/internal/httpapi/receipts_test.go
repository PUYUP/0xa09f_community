package httpapi

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestReceiptInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	n, neg := int64(100), int64(-1)
	line := []receiptLineInput{{PartID: 1, Quantity: 2, Cost: &n}}
	for name, tc := range map[string]struct {
		in receiptInput
		ok bool
	}{
		"complete":                         {receiptInput{Shop: " Glodok ", BoughtOn: "2026-12-31", Shipping: &n, Lines: line}, true},
		"already tomorrow somewhere":       {receiptInput{BoughtOn: "2027-01-01", Lines: line}, true},
		"still to come":                    {receiptInput{BoughtOn: "2027-01-02", Lines: line}, false},
		"no day":                           {receiptInput{Lines: line}, false},
		"not a day":                        {receiptInput{BoughtOn: "2026-02-30", Lines: line}, false},
		"long ago by mistake":              {receiptInput{BoughtOn: "0202-01-01", Lines: line}, false},
		"negative shipping":                {receiptInput{BoughtOn: "2026-12-31", Shipping: &neg, Lines: line}, false},
		"negative price":                   {receiptInput{BoughtOn: "2026-12-31", Lines: []receiptLineInput{{PartID: 1, Quantity: 1, Cost: &neg}}}, false},
		"none of a part":                   {receiptInput{BoughtOn: "2026-12-31", Lines: []receiptLineInput{{PartID: 1}}}, false},
		"the same part twice":              {receiptInput{BoughtOn: "2026-12-31", Lines: []receiptLineInput{line[0], line[0]}}, false},
		"too many parts":                   {receiptInput{BoughtOn: "2026-12-31", Lines: make([]receiptLineInput, maxReceiptLines+1)}, false},
		"too many files":                   {receiptInput{BoughtOn: "2026-12-31", Lines: line, Files: make([]receiptFileInput, maxReceiptFiles+1)}, false},
		"a note over two thousand letters": {receiptInput{BoughtOn: "2026-12-31", Lines: line, Note: strings.Repeat("é", 2001)}, false},
	} {
		if msg := tc.in.clean(now); (msg == "") != tc.ok {
			t.Errorf("%s: %q", name, msg)
		}
	}
}

func TestBoughtAt(t *testing.T) {
	now := time.Date(2026, 12, 31, 9, 30, 0, 0, time.UTC)
	on := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	if got := boughtAt(on(30), now); !got.Equal(on(30).Add(12 * time.Hour)) {
		t.Errorf("yesterday: %v", got)
	}
	if got := boughtAt(on(31), now); !got.Equal(now) {
		t.Errorf("today: %v", got)
	}
	if got := boughtAt(on(31).AddDate(0, 0, 1), now); !got.Equal(now) { // tomorrow, ahead of UTC: never in the future
		t.Errorf("tomorrow: %v", got)
	}
}

func TestReceiptTotal(t *testing.T) {
	idr := pgtype.Text{String: "IDR", Valid: true}
	got := receiptTotal(idr, 300, pgtype.Int8{Int64: 50, Valid: true}, 25, 1)
	if len(got.Totals) != 1 || got.Totals[0] != (money{375, "IDR"}) || got.Unpriced != 1 {
		t.Errorf("got %+v", got)
	}
	if got := receiptTotal(idr, 0, pgtype.Int8{}, 0, 2); len(got.Totals) != 0 { // unknown is not free
		t.Errorf("no price said: %+v", got)
	}
	if got := receiptTotal(pgtype.Text{}, 0, pgtype.Int8{}, 0, 2); len(got.Totals) != 0 || got.Unpriced != 2 {
		t.Errorf("no currency: %+v", got)
	}
}

func TestCleanFileName(t *testing.T) {
	for in, want := range map[string]string{"nota  toko.jpg": "nota toko.jpg", `C:\x\nota.pdf`: "nota.pdf", "../../etc/passwd": "passwd", "": "Receipt", "a\x00b.pdf": "ab.pdf"} {
		if got := cleanFileName(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
