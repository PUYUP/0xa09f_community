package httpapi

import (
	"strings"
	"testing"
	"time"
)

func TestBagInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name string
		in   bagInput
		bad  string // the field that is wrong
	}{
		{"only a name", bagInput{Name: " Door   hinge "}, ""},
		{"all of it", bagInput{Name: "Hinge", Number: 12, Side: "front_left", FastenerCount: 4, Verdict: "refurbish", RemovedOn: "2026-12-30", Mark: "original", MarkYear: 1971}, ""},
		{"no name", bagInput{Origin: "Door"}, "name"},
		{"a side there is none of", bagInput{Name: "x", Side: "top"}, "side"},
		{"a verdict there is none of", bagInput{Name: "x", Verdict: "sell"}, "verdict"},
		{"off tomorrow week", bagInput{Name: "x", RemovedOn: "2027-01-07"}, "removed_on"},
		{"a mark there is none of", bagInput{Name: "x", Mark: "rusty"}, "mark"},
		{"too old a year", bagInput{Name: "x", Mark: "nb", MarkYear: 1500}, "year"},
		{"fewer than no bolts", bagInput{Name: "x", FastenerCount: -1}, "fastener_count"},
		{"a long note", bagInput{Name: "x", Note: strings.Repeat("x", 1001)}, "note"},
	} {
		if field, msg := c.in.clean(now); field != c.bad || (msg == "") != (c.bad == "") {
			t.Errorf("%s: %q %q", c.name, field, msg)
		}
	}
	in := bagInput{Name: " Door   hinge ", MarkYear: 1971}
	in.clean(now)
	if in.Name != "Door hinge" || in.RemovedOn != "2026-12-31" || in.MarkYear != 0 {
		t.Errorf("not tidied: %+v", in)
	}
}

func TestSentOutInput(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	one, less := []sentPartInput{{Name: "Front bumper"}}, int64(-1)
	for _, c := range []struct {
		name string
		in   sentOutInput
		bad  string
	}{
		{"plain", sentOutInput{Shop: "Chrome shop", Work: "Chrome plating", Parts: one}, ""},
		{"a bag says its name", sentOutInput{Shop: "x", Work: "x", Parts: []sentPartInput{{BagID: 3}}}, ""},
		{"nobody", sentOutInput{Work: "x", Parts: one}, "shop"},
		{"nothing to do", sentOutInput{Shop: "x", Parts: one}, "work"},
		{"no parts", sentOutInput{Shop: "x", Work: "x"}, "parts"},
		{"a part without a name", sentOutInput{Shop: "x", Work: "x", Parts: []sentPartInput{{}}}, "parts"},
		{"a bag twice", sentOutInput{Shop: "x", Work: "x", Parts: []sentPartInput{{BagID: 3}, {BagID: 3}}}, "parts"},
		{"promised before it went", sentOutInput{Shop: "x", Work: "x", Parts: one, SentOn: "2026-12-10", PromisedOn: "2026-12-09"}, "promised_on"},
		{"less than nothing", sentOutInput{Shop: "x", Work: "x", Parts: one, Amount: &less}, "amount"},
	} {
		if field, msg := c.in.clean(now); field != c.bad || (msg == "") != (c.bad == "") {
			t.Errorf("%s: %q %q", c.name, field, msg)
		}
	}
}
