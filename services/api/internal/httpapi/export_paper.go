package httpapi

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"a09f/api/internal/paper"
	"a09f/api/internal/qty"
	"a09f/api/internal/richtext"
)

// An item's history in words, for paper (paper.WriteHistory). The labels are
// those of the site (lib/assets.ts, lib/outcomes.ts, lib/jobs.ts, lib/units.ts).

var (
	statusLabels = map[string]string{"received": "Received", "diagnosing": "Diagnosing", "waiting_parts": "Awaiting parts", "in_repair": "In repair", "testing": "Testing",
		"done": "Done", "idea": "Idea", "breadboard": "Breadboard", "building": "Building", "working": "Working"}
	outcomeLabels   = map[string]string{"fixed": "Fixed", "partly_fixed": "Partly fixed", "not_repairable": "Not repairable", "returned_unrepaired": "Returned unrepaired"}
	jobStatusLabels = map[string]string{"todo": "To do", "in_progress": "In progress", "waiting": "Waiting", "done": "Done", "not_needed": "Not needed"}
	originLabels    = map[string]string{"new": "New", "nos": "New old stock", "reproduction": "Reproduction", "used": "Used", "donor": "From a donor", "refurbished": "Refurbished"}
	costLabels      = map[string]string{"stock": "Parts from the stock", "part": "Parts bought for it", "material": "Materials", "outside_work": "Outside work", "shipping": "Shipping",
		"tool_hire": "Tool hire", "other": "Other", "item": "The item itself", "money_back": "Money back"}
	estimateLabels  = map[string]string{"draft": "draft", "sent": "sent", "approved": "approved", "refused": "refused"}
	conditionLabels = map[string]string{"working": "Working", "needs_calibration": "Needs calibration", "partly_working": "Partly working", "broken": "Broken", "in_repair": "In repair", "retired": "Retired"}
	foundLabels     = map[string]string{"within": "found within its limits", "outside": "found outside its limits"}
	resultLabels    = map[string]string{"pass": "Pass", "fail": "Fail", "na": "Not needed"}
)

func longDay(t time.Time) string { return t.UTC().Format("Jan 2, 2006") }

// dayWords is "2026-12-31" in words.
func dayWords(s string) string {
	if t := dayOf(s); t != nil {
		return longDay(*t)
	}
	return ""
}

// timeWords is "2 h 30 min".
func timeWords(minutes int64) string {
	h, m := minutes/60, minutes%60
	switch {
	case h == 0:
		return fmt.Sprintf("%d min", m)
	case m == 0:
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d h %d min", h, m)
}

// said joins what there is to say.
func said(sep string, all ...string) string {
	var out []string
	for _, s := range all {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}

// facts leaves out those with nothing to say.
func facts(all ...paper.Fact) []paper.Fact {
	var out []paper.Fact
	for _, f := range all {
		if strings.TrimSpace(f.Text) != "" {
			out = append(out, f)
		}
	}
	return out
}

// countOf is "2× EL84", "3.5 m of wire".
func countOf(n qty.Qty, unit, name string) string {
	if unit == "" || unit == "pcs" {
		return n.String() + "× " + name
	}
	return n.With(unit) + " of " + name
}

// partName is its name and its number, which many names have in them already.
func partName(p logPart) string {
	if strings.Contains(strings.ToLower(p.PartName), strings.ToLower(p.PartNumber)) {
		return p.PartName
	}
	return p.PartName + ", " + p.PartNumber
}

// partWords is a line of parts: "2× EL84 (new old stock) at V3, V4; taken out: EL84, worn".
func partWords(p logPart) string {
	out := ""
	if p.PartName != "" {
		out = countOf(p.Quantity, p.Unit, partName(p))
		if p.Origin != "" {
			out += " (" + strings.ToLower(originLabels[p.Origin]) + ")"
		}
	}
	if p.Place != "" {
		out = said(" at ", cmp.Or(out, "Nothing"), p.Place)
	}
	switch {
	case p.Removed == "":
	case p.PartName == "":
		out = "Taken out: " + p.Removed
		if p.Place != "" {
			out += ", at " + p.Place
		}
	default:
		out += "; taken out: " + p.Removed
	}
	return out
}

// limitsWords is what a reading should be: "4.75 to 5.25 V", "up to 50 mV".
func limitsWords(r readingRow) string {
	out := ""
	switch {
	case r.Min != nil && r.Max != nil:
		out = numberText(r.Min) + " to " + numberText(r.Max)
	case r.Min != nil:
		out = "at least " + numberText(r.Min)
	case r.Max != nil:
		out = "up to " + numberText(r.Max)
	default:
		out = r.Expected
	}
	if out != "" && r.Unit != "" {
		out += " " + r.Unit
	}
	return out
}

func totalWords(t costSum) string {
	var out []string
	for _, m := range t.Totals {
		out = append(out, paper.Amount(m.Amount, m.Currency))
	}
	if t.Unpriced > 0 {
		out = append(out, fmt.Sprintf("%d without a price", t.Unpriced))
	}
	return strings.Join(out, ", ")
}

func (s *Server) historyPaper(ctx context.Context, ac assetCtx, h itemHistory) paper.History {
	a := h.Item
	p := paper.History{Private: h.Private, Name: a.Name, ExportedAt: h.ExportedAt, About: richtext.Parse(a.Notes)}
	year := ""
	if a.Year != nil {
		year = fmt.Sprint(*a.Year)
	}
	serial, engine := "", ""
	if a.Serial != "" {
		serial = "serial " + a.Serial
	}
	if a.EngineCode != "" {
		engine = "engine " + a.EngineCode
	}
	p.Make = said(" · ", a.Brand, a.Model, a.Generation, year, engine, serial)
	if ac.w != nil {
		p.Workshop = ac.w.Name
		if ac.w.Visibility == "public" && !ac.a.PeopleOnly {
			_, host, _ := strings.Cut(s.frontendURL, "://")
			p.Link = fmt.Sprintf("%s/w/%s/%s/%d", host, ac.w.Slug, itemSection(a.Kind), a.ID)
		}
		p.LogoPNG = s.paperLogo(ctx, workshopCtx{w: *ac.w})
	}

	status := ""
	if a.Status != nil {
		status = said(", ", statusLabels[*a.Status], strings.ToLower(outcomeLabels[a.Outcome]))
	}
	var from, to, hours, jobs string
	if n := len(h.Log); n > 0 {
		from, to = longDay(h.Log[0].WorkedAt), longDay(h.Log[n-1].WorkedAt)
	}
	if a.Minutes != nil && *a.Minutes > 0 {
		hours = timeWords(*a.Minutes)
	}
	if a.JobsTotal != nil && *a.JobsTotal > 0 {
		jobs = fmt.Sprintf("%d of %d done", *a.JobsDone, *a.JobsTotal)
	}
	odo := ""
	if a.Odometer != nil {
		odo = a.Odometer.String() + " on " + longDay(a.Odometer.On)
	}
	partOf := ""
	if a.PartOf != nil {
		partOf = a.PartOf.Name
	}
	p.Facts = facts(paper.Fact{Label: "Status", Text: status}, paper.Fact{Label: "Part of", Text: partOf}, paper.Fact{Label: "Odometer", Text: odo}, paper.Fact{Label: "First entry", Text: from}, paper.Fact{Label: "Last entry", Text: to},
		paper.Fact{Label: "Work", Text: hours}, paper.Fact{Label: "Jobs", Text: jobs},
		paper.Fact{Label: "With a logbook of their own", Text: piecesInWords(a.Pieces)})
	p.Summary = facts(paper.Fact{Label: "Symptom", Text: a.Symptom}, paper.Fact{Label: "Cause", Text: a.Cause}, paper.Fact{Label: "Fix", Text: a.Fix},
		paper.Fact{Label: "Why not", Text: a.OutcomeReason})
	if a.Owner != nil {
		p.Only = facts(paper.Fact{Label: "Owner", Text: a.Owner.Name}, paper.Fact{Label: "Contact", Text: a.Owner.Contact}, paper.Fact{Label: "Address", Text: a.Owner.Address})
	}
	if v := a.Identity; v != nil {
		p.Only = append(p.Only, facts(paper.Fact{Label: "Number plate", Text: v.Plate}, paper.Fact{Label: vinLabel(a.VehicleType), Text: v.VIN}, paper.Fact{Label: "Engine number", Text: v.EngineNo},
			paper.Fact{Label: "Gearbox number", Text: v.GearboxNo}, paper.Fact{Label: "Body number", Text: v.BodyNo}, paper.Fact{Label: "Other numbers", Text: v.Other})...)
	}
	for _, j := range a.Jobs {
		job := paper.HistoryJob{Name: j.Name}
		took, when := "", ""
		if j.Minutes != nil && *j.Minutes > 0 {
			took = timeWords(*j.Minutes)
		}
		if j.Status == "done" && j.DoneAt != nil {
			when = " on " + longDay(*j.DoneAt)
		}
		job.About = said(" · ", jobStatusLabels[j.Status]+when, took, j.Note)
		for _, t := range j.Tasks {
			job.Tasks = append(job.Tasks, paper.HistoryTask{Text: t.Text, Done: t.Done})
		}
		p.Jobs = append(p.Jobs, job)
	}
	unitNames := map[int64]string{}
	for i, u := range a.Units {
		name := cmp.Or(u.Label, fmt.Sprintf("Unit %d", i+1))
		unitNames[u.ID] = name
		if len(a.Units) > 1 || u.Condition != "working" || u.Serial != "" || u.ConditionNote != "" {
			serial := ""
			if u.Serial != "" {
				serial = "serial " + u.Serial
			}
			p.Units = append(p.Units, paper.Fact{Label: name, Text: said(" · ", conditionLabels[u.Condition], serial, u.ConditionNote)})
		}
	}
	for i := len(a.Calibrations) - 1; i >= 0; i-- { // the oldest first
		k := a.Calibrations[i]
		by, against, certificate, next, adjusted := "", "", "", "", ""
		if k.By != "" {
			by = "by " + k.By
		}
		if k.Reference != "" {
			against = "against " + k.Reference
		}
		if k.Certificate != "" {
			certificate = "certificate " + k.Certificate
		}
		if k.Adjusted {
			adjusted = "adjusted"
		}
		if k.DueOn != "" {
			next = "next due " + dayWords(k.DueOn)
		}
		unit := ""
		if len(a.Units) > 1 {
			unit = unitNames[k.UnitID]
		}
		p.Calibrations = append(p.Calibrations, paper.Fact{Label: dayWords(k.CalibratedOn), Text: said(" · ", unit, said(" ", by, against), foundLabels[k.Found], adjusted, certificate, k.Note, next)})
	}
	columns := [2]string{"Before", "After"}
	if a.Kind == "tool" {
		columns = [2]string{"As found", "As left"}
	}
	for _, sh := range h.Readings {
		with := ""
		if sh.Tool != nil {
			with = "measured with " + sh.Tool.ToolName
		}
		sheet := paper.HistorySheet{Name: sh.Name, About: said(" · ", said(" and ", dayWords(sh.BeforeOn), dayWords(sh.AfterOn)), with, sh.Note), Columns: columns}
		for _, r := range sh.Rows {
			if r.Before == "" && r.After == "" { // not measured
				continue
			}
			value := func(v string) string {
				if _, number := plainNumber(v); number && r.Unit != "" {
					return v + " " + r.Unit
				}
				return v
			}
			sheet.Rows = append(sheet.Rows, paper.HistoryReading{What: said(", ", r.Place, r.Label, r.Note), Limits: limitsWords(r), Before: value(r.Before), After: value(r.After),
				BeforeOut: r.BeforeState == "low" || r.BeforeState == "high", AfterOut: r.AfterState == "low" || r.AfterState == "high"})
		}
		if len(sheet.Rows) > 0 {
			p.Sheets = append(p.Sheets, sheet)
		}
	}
	for _, k := range h.Checklists {
		if k.EntryID != 0 || k.Checked == 0 { // in the logbook; or only a plan
			continue
		}
		done := fmt.Sprintf("%d of %d checked", k.Checked, len(k.Items))
		list := paper.HistoryChecks{Name: k.Name, About: said(" · ", done, k.Note)}
		for _, i := range k.Items {
			list.Items = append(list.Items, paper.HistoryCheck{Section: i.Section, Text: i.Text, Result: resultLabels[i.Result], Note: said(". ", i.Value, i.Note)})
		}
		p.Checks = append(p.Checks, list)
	}
	for i := len(a.Fitted) - 1; i >= 0; i-- { // the oldest first
		f := a.Fitted[i]
		part := paper.HistoryPart{Day: longDay(f.WorkedAt), Part: "–", Place: f.Place, Removed: f.Removed}
		if f.PartName != "" {
			part.Part, part.Quantity = said(", ", partName(f.logPart), originLabels[f.Origin]), f.Quantity.With(f.Unit)
		}
		p.Parts = append(p.Parts, part)
	}
	h.vehicleOnPaper(&p)
	if a.Costs != nil && len(a.Costs.Kinds) > 0 {
		for _, k := range a.Costs.Kinds {
			p.Costs = append(p.Costs, paper.Fact{Label: costLabels[k.Kind], Text: totalWords(k.Total)})
		}
		p.Costs = append(p.Costs, paper.Fact{Label: "Total", Text: totalWords(a.Costs.Total)})
		for i := len(a.Costs.Lines) - 1; i >= 0; i-- { // the oldest first
			l := a.Costs.Lines[i]
			amount := l.Cost.Amount
			if l.Kind == "money_back" {
				amount = -amount
			}
			p.Spent = append(p.Spent, paper.HistoryCost{Day: dayWords(l.PaidOn), What: cmp.Or(l.Description, costLabels[l.Kind]), From: l.Vendor, Amount: paper.Amount(amount, l.Cost.Currency)})
		}
	}
	if a.Estimates != nil {
		for _, e := range *a.Estimates {
			p.Bills = append(p.Bills, paper.Fact{Label: e.Number, Text: said(" · ", dayWords(e.IssuedOn), paper.Amount(e.Total.Amount, e.Total.Currency), estimateLabels[e.Status])})
		}
	}
	if a.Invoices != nil {
		for _, v := range *a.Invoices {
			paid, warranty := "not paid", ""
			if v.PaidOn != "" {
				paid = "paid on " + dayWords(v.PaidOn)
			}
			if v.Warranty != "" {
				warranty = "warranty until " + dayWords(v.Warranty)
			}
			p.Bills = append(p.Bills, paper.Fact{Label: v.Number, Text: said(" · ", dayWords(v.IssuedOn), paper.Amount(v.Total.Amount, v.Total.Currency), paid, warranty)})
		}
	}
	if a.Documents != nil {
		for _, d := range *a.Documents {
			if d.IsFile {
				p.Documents = append(p.Documents, d.Title)
			} else {
				p.Documents = append(p.Documents, d.Title+": "+d.URL)
			}
		}
	}
	for _, d := range a.Links {
		p.Documents = append(p.Documents, d.Title+": "+d.URL)
	}
	s.entriesOnPaper(ctx, &p, h)
	return p
}

// entriesOnPaper adds the logbook and its photos.
func (s *Server) entriesOnPaper(ctx context.Context, p *paper.History, h itemHistory) {
	type want struct {
		address string
		to      *paper.Photo
	}
	var wanted []want
	if len(h.Item.Photos) > 0 {
		p.Cover = &paper.Photo{}
		wanted = append(wanted, want{h.Item.Photos[0].ThumbURL, p.Cover})
	}
	all, over := 0, 0
	for _, e := range h.Log {
		on := paper.HistoryEntry{Day: e.WorkedAt.UTC(), Title: e.Title, Body: richtext.Parse(e.Body)}
		job, took, status, odo := "", "", "", ""
		if e.Job != nil {
			if job = e.Job.Name; e.FinishedJob {
				job += " (finished)"
			}
		}
		if e.Minutes > 0 {
			took = timeWords(int64(e.Minutes))
		}
		if e.Status != nil {
			status = "Now: " + strings.ToLower(statusLabels[*e.Status])
		}
		if e.Odometer != nil {
			odo = e.Odometer.String()
		}
		on.About = said(" · ", e.By, job, took, odo, status)
		var tools, files []string
		for _, l := range e.Parts {
			label := "Fitted"
			if l.PartName == "" {
				label = "Parts"
			}
			on.Lines = append(on.Lines, paper.Fact{Label: label, Text: partWords(l)})
		}
		for _, t := range e.Tools {
			tools = append(tools, t.ToolName)
		}
		for _, f := range e.Attachments {
			files = append(files, f.Name)
		}
		for _, n := range e.Needed {
			on.Lines = append(on.Lines, paper.Fact{Label: "Needed", Text: said(", ", countOf(n.Quantity, n.Unit, n.PartName), n.Note)})
		}
		on.Lines = append(on.Lines, facts(paper.Fact{Label: "Tools", Text: strings.Join(tools, ", ")}, paper.Fact{Label: "Files", Text: strings.Join(files, ", ")})...)
		for _, f := range e.Photos {
			if all == exportPhotos {
				over++
				continue
			}
			all++
			on.Photos = append(on.Photos, paper.Photo{Name: f.Caption})
		}
		for i := range on.Photos {
			wanted = append(wanted, want{e.Photos[i].ThumbURL, &on.Photos[i]})
		}
		p.Entries = append(p.Entries, on)
	}
	// A few at a time: each is a request to the store.
	next := make(chan want)
	var wait sync.WaitGroup
	for range 8 {
		wait.Go(func() {
			for w := range next {
				w.to.JPEG = s.loadPhoto(ctx, w.address)
			}
		})
	}
	for _, w := range wanted {
		next <- w
	}
	close(next)
	wait.Wait()
	unread := 0
	for _, w := range wanted {
		if w.to.JPEG == nil {
			unread++
		}
	}
	if over > 0 {
		p.Missing = fmt.Sprintf("The first %d photos are in this document. The ZIP export has all %d.", exportPhotos, exportPhotos+over)
	}
	if unread > 0 {
		p.Missing = said(" ", p.Missing, fmt.Sprintf("Photos that could not be read: %d.", unread))
	}
}
