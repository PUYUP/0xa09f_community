package httpapi

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/qty"
	"a09f/api/internal/store"
)

func TestInvoiceInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	good := func() invoiceInput {
		return invoiceInput{billInput: billInput{IssuedOn: "2026-12-31", Customer: deviceOwner{Name: " Budi "}, Lines: []invoiceLine{{"work", "Recapping", qty.Of(1), "h", 5000}, {"part", "EL84", qty.Of(2), "pcs", 1000}}}}
	}
	in := good()
	if msg := in.clean(now); msg != "" || in.Customer.Name != "Budi" {
		t.Fatalf("a good one: %q, %q", msg, in.Customer.Name)
	}
	if in.Lines[0].Unit != "h" || in.Lines[1].Unit != "" { // pieces are just a number
		t.Errorf("units: %+v", in.Lines)
	}
	for name, change := range map[string]func(*invoiceInput){
		"no customer":            func(in *invoiceInput) { in.Customer.Name = " " },
		"no lines":               func(in *invoiceInput) { in.Lines = nil },
		"another kind of line":   func(in *invoiceInput) { in.Lines[0].Kind = "tax" },
		"nothing described":      func(in *invoiceInput) { in.Lines[0].Description = "  " },
		"none of it":             func(in *invoiceInput) { in.Lines[0].Quantity = 0 },
		"no such unit":           func(in *invoiceInput) { in.Lines[0].Unit = "bag" },
		"warranty already over":  func(in *invoiceInput) { in.WarrantyUntil = "2026-12-30" },
		"no such warranty day":   func(in *invoiceInput) { in.WarrantyUntil = "next year" },
		"warranty for ever":      func(in *invoiceInput) { in.WarrantyUntil = "2999-01-01" },
		"a negative price":       func(in *invoiceInput) { in.Lines[0].UnitPrice = -1 },
		"past what adds up":      func(in *invoiceInput) { in.Lines[1].UnitPrice = maxCost },
		"discount over the rest": func(in *invoiceInput) { in.Discount = 7001 },
		"negative discount":      func(in *invoiceInput) { in.Discount = -1 },
		"a day to come":          func(in *invoiceInput) { in.IssuedOn = "2027-01-02" },
		"no day":                 func(in *invoiceInput) { in.IssuedOn = "" },
		"too many lines":         func(in *invoiceInput) { in.Lines = make([]invoiceLine, maxInvoiceLines+1) },
		"a long note":            func(in *invoiceInput) { in.Note = strings.Repeat("é", 2001) },
		"an unknown currency":    func(in *invoiceInput) { in.Currency = "XQQ" },
	} {
		in := good()
		change(&in)
		if in.clean(now) == "" {
			t.Errorf("accepted: %s", name)
		}
	}
	in = good()
	in.Discount = 7000 // all of it: free of charge
	if msg := in.clean(now); msg != "" {
		t.Errorf("a full discount: %q", msg)
	}
}

func TestEstimateInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	for until, want := range map[string]bool{"": true, "2026-12-31": true, "2027-01-30": true, "2026-12-30": false, "soon": false, "2999-01-01": false} {
		in := estimateInput{billInput: billInput{IssuedOn: "2026-12-31", Customer: deviceOwner{Name: "Budi"}, Lines: []invoiceLine{{"work", "Recapping", qty.Of(1), "h", 5000}}}, ValidUntil: until}
		if msg := in.clean(now); (msg == "") != want || want && in.valid.Valid != (until != "") {
			t.Errorf("valid until %q: %q, %+v", until, msg, in.valid)
		}
	}
	in := estimateInput{billInput: billInput{IssuedOn: "2026-12-31"}}
	if in.clean(now) == "" {
		t.Error("accepted: nobody to pay, and nothing to pay for")
	}
}

func TestExpired(t *testing.T) {
	until := pgtype.Date{Time: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), Valid: true}
	last, after := time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		status string
		until  pgtype.Date
		now    time.Time
		want   bool
	}{{"sent", until, last, false}, {"sent", until, after, true}, {"draft", until, after, true}, {"approved", until, after, false}, {"refused", until, after, false}, {"sent", pgtype.Date{}, after, false}} {
		if got := expired(c.status, c.until, c.now); got != c.want {
			t.Errorf("%s at %s: %v", c.status, c.now, got)
		}
	}
}

func TestDeviceText(t *testing.T) {
	for _, tc := range []struct {
		a    store.Asset
		want string
	}{
		{store.Asset{Name: "Philips B5X42A", Brand: "Philips", Model: "B5X42A", Serial: "123"}, "Philips B5X42A, serial 123"},
		{store.Asset{Name: "Kitchen radio", Brand: "Philips", Model: "B5X"}, "Kitchen radio Philips B5X"},
		{store.Asset{Name: "Amp"}, "Amp"},
	} {
		if got := deviceText(tc.a, vehicleIdentity{}); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
}
