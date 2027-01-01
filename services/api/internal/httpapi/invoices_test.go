package httpapi

import (
	"strings"
	"testing"
	"time"

	"a09f/api/internal/qty"
	"a09f/api/internal/store"
)

func TestInvoiceInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC)
	good := func() invoiceInput {
		return invoiceInput{IssuedOn: "2026-12-31", Customer: deviceOwner{Name: " Budi "}, Lines: []invoiceLine{{"work", "Recapping", qty.Of(1), "h", 5000}, {"part", "EL84", qty.Of(2), "pcs", 1000}}}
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

func TestDeviceText(t *testing.T) {
	for _, tc := range []struct {
		a    store.Asset
		want string
	}{
		{store.Asset{Name: "Philips B5X42A", Brand: "Philips", Model: "B5X42A", Serial: "123"}, "Philips B5X42A, serial 123"},
		{store.Asset{Name: "Kitchen radio", Brand: "Philips", Model: "B5X"}, "Kitchen radio Philips B5X"},
		{store.Asset{Name: "Amp"}, "Amp"},
	} {
		if got := deviceText(tc.a); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
}
