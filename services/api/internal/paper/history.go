package paper

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"a09f/api/internal/richtext"
)

// History is all that was done to one repair, project or tool, from the
// start: to print, to hand over with it, or to keep.
type History struct {
	Private  bool // with what only the workshop's people see
	Workshop string
	LogoPNG  []byte // nil: none
	Name     string
	Make     string // "Philips · B5X42A · 1956 · serial 4711"
	Link     string // where it is on the site; "": nowhere others can open
	Cover    *Photo
	Facts    []Fact // its status, when it started...
	About    []richtext.Block
	Summary  []Fact // what was wrong with it, why, and what fixed it
	Only     []Fact // Private: whose it is...

	Units        []Fact // a tool's: their condition
	Calibrations []Fact // by day, the oldest first

	Jobs    []HistoryJob
	Entries []HistoryEntry // the oldest first
	Sheets  []HistorySheet
	Checks  []HistoryChecks
	Parts   []HistoryPart
	// A vehicle's: how original its parts are (part, mark, year, note), and
	// Private what came off it (bag, part, bolts, kept at, state) and what was
	// sent out (day, to, work, parts).
	Original [][]string
	Bags     [][]string
	Sent     [][]string

	Costs     []Fact // Private: the kinds, and the total last
	Spent     []HistoryCost
	Bills     []Fact // Private
	Documents []string

	// Photos that are not in it ("": all are), and what that means.
	Missing    string
	ExportedAt time.Time
}

type Fact struct{ Label, Text string }

// HistoryCost is something paid for it, of what Costs adds up.
type HistoryCost struct{ Day, What, From, Amount string }

type HistoryJob struct {
	Name, About string // About: "Done · 3.5 h"
	Tasks       []HistoryTask
}

type HistoryTask struct {
	Text string
	Done bool
}

type HistoryEntry struct {
	Day    time.Time
	Title  string
	About  string // "Budi · Power supply · 2.5 h"
	Body   []richtext.Block
	Lines  []Fact // parts fitted, tools used, files
	Photos []Photo
}

type HistorySheet struct {
	Name, About string
	Columns     [2]string // what its two are called: before and after, as found and as left
	Rows        []HistoryReading
}

type HistoryReading struct {
	What, Limits, Before, After string
	BeforeOut, AfterOut         bool // out of its limits
}

type HistoryChecks struct {
	Name, About string
	Items       []HistoryCheck
}

type HistoryCheck struct{ Section, Text, Result, Note string }

type HistoryPart struct{ Day, Part, Quantity, Place, Removed string }

// WriteHistory makes the PDF.
func WriteHistory(h History) ([]byte, error) {
	foot := "Exported from a09f.com on " + h.ExportedAt.UTC().Format("Jan 2, 2006")
	if h.Private {
		foot += ". For the workshop only"
	}
	d := newDoc(printable(h.Name), foot, h.ExportedAt)
	d.SetSubject("The history of its repair", true)

	d.top(h)
	if len(h.About) > 0 {
		d.Ln(4)
		d.rich(h.About, margin)
	}
	if len(h.Summary) > 0 {
		d.section("In short")
		d.facts(h.Summary)
	}
	if h.Private && len(h.Only) > 0 {
		d.section("For the workshop only")
		d.facts(h.Only)
	}
	if len(h.Jobs) > 0 {
		d.section("Jobs")
		for _, j := range h.Jobs {
			d.job(j)
		}
	}
	if len(h.Entries) > 0 {
		d.section("Logbook")
		for i, e := range h.Entries {
			if i > 0 {
				d.Ln(3)
			}
			d.entry(e)
		}
	}
	if len(h.Units) > 0 {
		d.section("Units")
		d.facts(h.Units)
	}
	if len(h.Calibrations) > 0 {
		d.section("Calibrations")
		d.facts(h.Calibrations)
	}
	if len(h.Sheets) > 0 {
		d.section("Readings")
		for _, s := range h.Sheets {
			d.sheet(s)
		}
	}
	if len(h.Checks) > 0 {
		d.section("Checklists")
		for _, c := range h.Checks {
			d.checks(c)
		}
	}
	if len(h.Parts) > 0 {
		d.section("Parts")
		rows := make([][]string, 0, len(h.Parts))
		for _, p := range h.Parts {
			rows = append(rows, []string{p.Day, p.Part, p.Quantity, p.Place, p.Removed})
		}
		d.grid([]column{{"Day", 24, "L"}, {"Fitted", 62, "L"}, {"Quantity", 20, "R"}, {"Place", 28, "L"}, {"Taken out", 40, "L"}}, rows, nil)
	}
	if len(h.Original) > 0 {
		d.section("Originality")
		d.grid([]column{{"Part", 58, "L"}, {"How original", 50, "L"}, {"Year", 14, "L"}, {"Note", 52, "L"}}, h.Original, nil)
	}
	if h.Private {
		if len(h.Bags) > 0 {
			d.section("Removed parts")
			d.grid([]column{{"Bag", 12, "L"}, {"Part", 54, "L"}, {"Bolts", 40, "L"}, {"Kept at", 30, "L"}, {"State", 38, "L"}}, h.Bags, nil)
		}
		if len(h.Sent) > 0 {
			d.section("Sent out")
			d.grid([]column{{"Day", 24, "L"}, {"To", 36, "L"}, {"Work", 48, "L"}, {"Parts", 66, "L"}}, h.Sent, nil)
		}
		if len(h.Costs) > 0 {
			d.section("What it cost")
			d.amounts(h.Costs)
			if len(h.Spent) > 0 {
				d.Ln(3)
				rows := make([][]string, 0, len(h.Spent))
				for _, c := range h.Spent {
					rows = append(rows, []string{c.Day, c.What, c.From, c.Amount})
				}
				d.grid([]column{{"Day", 24, "L"}, {"Paid for", 72, "L"}, {"From", 44, "L"}, {"Amount", 34, "R"}}, rows, nil)
			}
		}
		if len(h.Bills) > 0 {
			d.section("Estimates and invoices")
			d.facts(h.Bills)
		}
	}
	if len(h.Documents) > 0 {
		d.section("Documents")
		for _, t := range h.Documents {
			d.bullet("•", t)
		}
	}
	if h.Missing != "" {
		d.Ln(6)
		d.font("", 9)
		d.grey()
		d.MultiCell(width, 5, h.Missing, "", "L", false)
	}
	return d.bytes()
}

// top is whose it is, what it is, and its photo.
func (d *doc) top(h History) {
	const pic = 62.0
	y, w := d.GetY(), width
	end := y
	if h.Cover != nil {
		if id, pw, ph, ok := d.photo(h.Cover.JPEG, pic, pic); ok {
			d.ImageOptions(id, margin+width-pw, y, pw, ph, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
			w, end = width-pw-6, y+ph
		}
	}
	x := margin
	if logo := onWhite(h.LogoPNG); logo != nil {
		d.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(logo))
		d.ImageOptions("logo", margin, y, 7, 7, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
		x += 9.5
	}
	d.font("", 10)
	d.grey()
	d.SetXY(x, y+0.8)
	d.MultiCell(w-(x-margin), 5.4, printable(h.Workshop), "", "L", false)
	d.SetXY(margin, d.GetY()+2.5)
	d.font("B", 18)
	d.ink()
	d.MultiCell(w, 8.4, printable(h.Name), "", "L", false)
	if h.Make != "" {
		d.Ln(0.5)
		d.font("", 10)
		d.grey()
		d.MultiCell(w, 5.4, printable(h.Make), "", "L", false)
	}
	d.Ln(3)
	for _, f := range h.Facts {
		d.fact(f, margin, w, 28)
	}
	if h.Link != "" {
		d.font("", 9)
		d.grey()
		d.Ln(1)
		d.WriteLinkString(5, h.Link, "https://"+h.Link)
		d.Ln(5)
	}
	d.SetXY(margin, max(d.GetY(), end))
}

// section starts a part of the document; never at the foot of a page alone.
func (d *doc) section(s string) {
	if d.left() < 32 {
		d.AddPage()
	} else {
		d.Ln(9)
	}
	d.font("B", 13)
	d.ink()
	d.CellFormat(width, 7, s, "", 1, "L", false, 0, "")
	d.rule()
	d.Ln(3)
}

func (d *doc) fact(f Fact, x, w, label float64) {
	d.font("", 10)
	lines := d.SplitText(printable(f.Text), w-label)
	if d.left() < 11 {
		d.AddPage()
	}
	d.SetX(x)
	d.grey()
	d.CellFormat(label, 5.4, f.Label, "", 0, "L", false, 0, "")
	d.ink()
	for i, l := range lines {
		if i > 0 && d.left() < 6 {
			d.AddPage()
		}
		d.SetX(x + label)
		d.CellFormat(w-label, 5.4, l, "", 1, "L", false, 0, "")
	}
	if len(lines) == 0 {
		d.Ln(5.4)
	}
}

func (d *doc) facts(all []Fact) {
	for _, f := range all {
		d.fact(f, margin, width, 32)
		d.Ln(0.8)
	}
}

// amounts are figures on the right, the last one the total.
func (d *doc) amounts(all []Fact) {
	for i, f := range all {
		if i == len(all)-1 {
			d.total(f.Label, f.Text)
			return
		}
		if d.left() < 9 {
			d.AddPage()
		}
		d.font("", 10)
		d.ink()
		d.CellFormat(width-2*colNum, 7, printable(f.Label), "", 0, "L", false, 0, "")
		d.CellFormat(2*colNum, 7, f.Text, "", 1, "R", false, 0, "")
		d.rule()
	}
}

func (d *doc) bullet(mark, s string) {
	d.font("", 10)
	d.ink()
	d.indented(margin, mark, func() { d.Write(5.4, printable(s)) })
}

// indented writes at x+6, with a mark before it.
func (d *doc) indented(x float64, mark string, write func()) {
	if d.left() < 7 {
		d.AddPage()
	}
	d.SetX(x)
	d.CellFormat(6, 5.4, mark, "", 0, "L", false, 0, "")
	d.SetLeftMargin(x + 6)
	d.SetX(x + 6)
	write()
	d.SetLeftMargin(margin)
	d.Ln(5.8)
}

func (d *doc) job(j HistoryJob) {
	if d.left() < 14 {
		d.AddPage()
	}
	d.font("B", 10)
	d.ink()
	d.MultiCell(width, 5.4, printable(j.Name), "", "L", false)
	d.font("", 9)
	d.grey()
	d.MultiCell(width, 5, j.About, "", "L", false)
	for _, t := range j.Tasks {
		mark := "○"
		if t.Done {
			mark = "✓"
		}
		d.font("", 9.5)
		d.ink()
		d.indented(margin, printable(mark), func() { d.Write(5.2, printable(t.Text)) })
	}
	d.Ln(2)
}

func (d *doc) entry(e HistoryEntry) {
	if d.left() < 28 {
		d.AddPage()
	}
	d.font("B", 11)
	d.ink()
	head := e.Day.Format("Jan 2, 2006")
	if e.Title != "" {
		head += "  " + e.Title
	}
	d.MultiCell(width, 6, printable(head), "", "L", false)
	d.font("", 9)
	d.grey()
	d.MultiCell(width, 5, printable(e.About), "", "L", false)
	d.Ln(1)
	d.rich(e.Body, margin)
	for _, l := range e.Lines {
		d.fact(l, margin, width, 24)
	}
	d.photos(e.Photos)
	d.Ln(3)
	d.rule()
}

// photo makes a picture ready, and says how large it is within a box; false:
// it cannot be read.
func (d *doc) photo(data []byte, w, h float64) (id string, pw, ph float64, ok bool) {
	c, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || c.Width == 0 || c.Height == 0 {
		return "", 0, 0, false
	}
	d.pictures++
	id = fmt.Sprintf("photo%d", d.pictures)
	d.RegisterImageOptionsReader(id, fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(data))
	scale := min(w/float64(c.Width), h/float64(c.Height))
	return id, float64(c.Width) * scale, float64(c.Height) * scale, true
}

// photos go two to a row, each with its caption.
func (d *doc) photos(all []Photo) {
	const gap = 6.0
	const w = (width - gap - 2) / 2
	type picture struct {
		id      string
		w, h    float64
		caption []string
	}
	var ready []picture
	for _, p := range all {
		id, pw, ph, ok := d.photo(p.JPEG, w, 80)
		if !ok {
			continue
		}
		d.font("", 8.5)
		var caption []string
		if p.Name != "" {
			if caption = d.SplitText(printable(p.Name), w); len(caption) > 4 {
				caption = append(caption[:3], caption[3]+"…")
			}
		}
		ready = append(ready, picture{id, pw, ph, caption})
	}
	for i := 0; i < len(ready); i += 2 {
		row := ready[i:min(i+2, len(ready))]
		tall := 0.0
		for _, p := range row {
			tall = max(tall, p.h+1+float64(len(p.caption))*4.2)
		}
		if d.left() < tall+3 {
			d.AddPage()
		}
		y := d.GetY() + 2
		for n, p := range row {
			x := margin + 1 + float64(n)*(w+gap) // in line with the text
			d.ImageOptions(p.id, x, y, p.w, p.h, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
			d.font("", 8.5)
			d.grey()
			for l, c := range p.caption {
				d.SetXY(x, y+p.h+1+float64(l)*4.2)
				d.CellFormat(w, 4.2, c, "", 0, "L", false, 0, "")
			}
		}
		d.SetXY(margin, y+tall+1)
	}
}

func (d *doc) sheet(s HistorySheet) {
	d.sub(s.Name, s.About)
	rows, red := make([][]string, 0, len(s.Rows)), map[[2]int]bool{}
	for i, r := range s.Rows {
		rows = append(rows, []string{r.What, r.Limits, r.Before, r.After})
		red[[2]int{i, 2}], red[[2]int{i, 3}] = r.BeforeOut, r.AfterOut
	}
	d.grid([]column{{"What", 72, "L"}, {"Should be", 42, "R"}, {s.Columns[0], 30, "R"}, {s.Columns[1], 30, "R"}}, rows, red)
	d.Ln(5)
}

func (d *doc) checks(c HistoryChecks) {
	d.sub(c.Name, c.About)
	rows := make([][]string, 0, len(c.Items))
	for _, i := range c.Items {
		rows = append(rows, []string{i.Section, i.Text, i.Result, i.Note})
	}
	d.grid([]column{{"Part", 34, "L"}, {"Check", 64, "L"}, {"Result", 24, "L"}, {"Found", 52, "L"}}, rows, nil)
	d.Ln(5)
}

// sub is the heading of a table.
func (d *doc) sub(name, about string) {
	if d.left() < 32 {
		d.AddPage()
	}
	d.font("B", 10.5)
	d.ink()
	d.MultiCell(width, 5.6, printable(name), "", "L", false)
	if about != "" {
		d.font("", 9)
		d.grey()
		d.MultiCell(width, 5, printable(about), "", "L", false)
	}
	d.Ln(0.5)
}

type column struct {
	title string
	width float64
	align string
}

// grid is a table whose cells wrap; a row never splits between pages. red:
// cells (row, column) to be seen.
func (d *doc) grid(cols []column, rows [][]string, red map[[2]int]bool) {
	const lh, pad = 4.6, 1.4
	head := func() {
		d.font("B", 8.5)
		d.grey()
		for _, c := range cols {
			d.CellFormat(c.width, 6, c.title, "", 0, c.align, false, 0, "")
		}
		d.Ln(6)
		d.rule()
	}
	head()
	for n, r := range rows {
		d.font("", 9)
		tall, cells := 1, make([][]string, len(cols))
		for i := range cols {
			if r[i] != "" {
				cells[i] = d.SplitText(printable(r[i]), cols[i].width-2)
			}
			tall = max(tall, len(cells[i]))
		}
		tall = min(tall, 50) // a page holds no more
		h := float64(tall)*lh + 2*pad
		if d.left() < h {
			d.AddPage()
			head()
			d.font("", 9)
		}
		x, y := margin, d.GetY()
		for i, c := range cols {
			if d.ink(); red[[2]int{n, i}] {
				d.SetTextColor(176, 32, 32)
			}
			for l := 0; l < min(len(cells[i]), tall); l++ {
				d.SetXY(x, y+pad+float64(l)*lh)
				d.CellFormat(c.width, lh, cells[i][l], "", 0, c.align, false, 0, "")
			}
			x += c.width
		}
		d.SetXY(margin, y+h)
		d.rule()
	}
}

// rich writes what someone wrote, at x.
func (d *doc) rich(blocks []richtext.Block, x float64) {
	for _, b := range blocks {
		size, lh := 10.0, 5.4
		switch b.Kind {
		case richtext.Code:
			d.code(b.Plain(), x)
			continue
		case richtext.Heading:
			if size, lh = 10.5, 5.8; b.Level == 1 {
				size, lh = 11.5, 6.2
			}
			if d.left() < 22 { // not the last thing on a page
				d.AddPage()
			}
		}
		at, mark := x, ""
		switch b.Kind {
		case richtext.Item:
			at += float64(min(b.Level, 4)) * 5
			mark = b.Mark
		case richtext.Quote:
			mark = "│"
		}
		write := func() {
			for _, s := range b.Spans {
				style := ""
				if s.Bold || b.Kind == richtext.Heading {
					style = "B"
				}
				d.font(style, size)
				if d.ink(); b.Kind == richtext.Quote {
					d.grey()
				}
				text := printable(s.Text)
				if s.Link == "" {
					d.Write(lh, text)
					continue
				}
				d.WriteLinkString(lh, text, s.Link)
				if !strings.Contains(s.Link, strings.TrimSuffix(s.Text, "…")) { // paper cannot be clicked
					d.Write(lh, " ("+printable(s.Link)+")")
				}
			}
		}
		if mark != "" {
			d.font("", size)
			d.grey()
			d.indented(at, printable(mark), write)
			continue
		}
		if d.left() < lh {
			d.AddPage()
		}
		d.SetLeftMargin(at)
		d.SetX(at)
		write()
		d.SetLeftMargin(margin)
		d.Ln(lh + 1.6)
	}
}

// code is set apart, its lines kept.
func (d *doc) code(s string, x float64) {
	d.font("", 8.5)
	d.ink()
	d.SetFillColor(243, 245, 246)
	d.SetX(x)
	d.MultiCell(width-(x-margin), 4.6, printable(strings.ReplaceAll(s, "\t", "    ")), "", "L", true)
	d.Ln(2)
}
