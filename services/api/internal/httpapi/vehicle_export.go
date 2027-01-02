package httpapi

// A vehicle's own lists in its export (export.go): how original its parts are,
// and in the private one what came off it and what was sent out.

import (
	"fmt"
	"strconv"

	"a09f/api/internal/paper"
)

func number(n int32) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(int(n))
}

// tablesOfVehicle are its lists for a spreadsheet; an empty one is left out.
func (h itemHistory) tablesOfVehicle() []textFile {
	var out []textFile
	put := func(name string, rows [][]string) {
		if len(rows) > 1 {
			out = append(out, table(name, rows))
		}
	}
	rows := [][]string{{"part", "mark", "year", "note"}}
	for _, p := range h.Item.Originality {
		rows = append(rows, []string{p.Component, markLabel(p.Mark), number(p.Year), p.Note})
	}
	put("originality.csv", rows)
	rows = [][]string{{"bag", "part", "where", "side", "removed_on", "bolts", "bolts_about", "kept_at", "verdict", "original_kept", "state", "state_on", "why", "job", "note"}}
	for _, b := range h.Bags {
		kept, job := "", ""
		if b.Kept {
			kept = "yes"
		}
		if b.Job != nil {
			job = b.Job.Name
		}
		rows = append(rows, []string{number(b.Number), b.Name, b.Origin, bagSides[b.Side], b.RemovedOn, number(b.FastenerCount), b.Fasteners, b.StoredAt, bagVerdicts[b.Verdict], kept,
			bagStates[b.State], b.StateOn, b.StateWhy, job, b.Note})
	}
	put("removed-parts.csv", rows)
	rows = [][]string{{"sent_on", "to", "contact", "work", "part", "bag", "quantity", "promised_on", "state", "state_on", "why", "note"}}
	for i := len(h.SentOut) - 1; i >= 0; i-- {
		o := h.SentOut[i]
		for _, p := range o.Parts {
			rows = append(rows, []string{o.SentOn, o.Shop, o.Contact, o.Work, p.Name, number(p.Bag), number(p.Quantity), o.PromisedOn, sentLabels[p.State], p.StateOn, p.StateWhy, o.Note})
		}
	}
	put("sent-out.csv", rows)
	return out
}

// vehicleFiles are the photos of its bags.
func (h itemHistory) vehicleFiles() []exportedFile {
	var out []exportedFile
	for _, b := range h.Bags {
		for i, p := range b.Photos {
			out = append(out, exportedFile{Path: fmt.Sprintf("photos/bag-%03d-%02d.jpg", b.Number, i+1), Caption: fmt.Sprintf("Bag %d: %s", b.Number, b.Name), URL: p.URL, at: h.Item.CreatedAt})
		}
	}
	return out
}

// vehicleOnPaper adds the same lists to the printed history.
func (h itemHistory) vehicleOnPaper(p *paper.History) {
	for _, o := range h.Item.Originality {
		p.Original = append(p.Original, []string{o.Component, markLabel(o.Mark), number(o.Year), o.Note})
	}
	for _, b := range h.Bags {
		bolts := b.Fasteners
		if b.FastenerCount > 0 {
			bolts = said(": ", fmt.Sprintf("%d bolts", b.FastenerCount), b.Fasteners)
		}
		state := bagVerdicts[b.Verdict]
		if b.State != "off" {
			state = said(", ", bagStates[b.State]+" "+dayWords(b.StateOn), b.StateWhy)
		}
		at := b.StoredAt
		if b.Kept {
			at = said(", ", "Original kept", at)
		}
		p.Bags = append(p.Bags, []string{number(b.Number), said(", ", b.Name, b.where()), bolts, at, state})
	}
	for i := len(h.SentOut) - 1; i >= 0; i-- { // the oldest first
		o := h.SentOut[i]
		parts := make([]string, 0, len(o.Parts))
		for _, part := range o.Parts {
			name := part.Name
			if part.Quantity > 1 {
				name = fmt.Sprintf("%d × %s", part.Quantity, name)
			}
			state := ""
			switch part.State {
			case "back":
				state = " (back " + dayWords(part.StateOn) + ")"
			case "gone":
				state = " (not coming back: " + part.StateWhy + ")"
			}
			parts = append(parts, name+state)
		}
		p.Sent = append(p.Sent, []string{dayWords(o.SentOn), o.Shop, o.Work, said("; ", parts...)})
	}
}

var sentLabels = map[string]string{"out": "Out", "back": "Back", "gone": "Not coming back"}
