// Package paper writes PDFs (A4): the workshop's bookkeeping (a purchase
// receipt, an estimate or an invoice for a customer), and the history of an
// item.
package paper

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"a09f/api/internal/qty"
)

// Geist, as on the site (SIL Open Font License, see fonts/OFL.txt).
var (
	//go:embed fonts/Geist-Regular.ttf
	regular []byte
	//go:embed fonts/Geist-SemiBold.ttf
	semiBold []byte

	glyphs = func() *sfnt.Font {
		f, err := sfnt.Parse(regular)
		if err != nil {
			panic(err)
		}
		return f
	}()
)

const (
	margin = 18.0 // mm
	width  = 210 - 2*margin
	bottom = 20.0
	colQty = 18.0
	colNum = 38.0
	colPt  = width - colQty - 2*colNum
	rowH   = 5.4
)

var en = message.NewPrinter(language.AmericanEnglish)

// Amount is "IDR 20,000" or "USD 2.50": the code, which is never mistaken for
// another country's sign on paper.
func Amount(hundredths int64, currency string) string {
	minus := ""
	if hundredths < 0 {
		minus, hundredths = "-", -hundredths
	}
	if hundredths%100 == 0 {
		return en.Sprintf("%s %s%d", currency, minus, hundredths/100)
	}
	return en.Sprintf("%s %s%d.%02d", currency, minus, hundredths/100, hundredths%100)
}

// each is what one cost; a small part keeps the digits it needs (0.025).
func each(cost int64, n qty.Qty, currency string) string {
	unit := float64(cost) * 10 / float64(n) // hundredths over thousandths
	switch {
	case math.Abs(unit-math.Round(unit)) < 0.00005:
		return en.Sprintf("%s %.0f", currency, unit)
	case unit < 1:
		s := fmt.Sprintf("%.4f", unit)
		for strings.HasSuffix(s, "0") && len(s)-strings.IndexByte(s, '.') > 3 {
			s = s[:len(s)-1]
		}
		return currency + " " + s
	}
	return en.Sprintf("%s %.2f", currency, unit)
}

// quantity is "1,200", "3.5 L".
func quantity(n qty.Qty, unit string) string {
	s := n.With(unit)
	if whole := int64(n) / 1000; whole >= 1000 {
		_, rest, _ := strings.Cut(s, strconv.FormatInt(whole, 10))
		s = en.Sprintf("%d", whole) + rest
	}
	return s
}

// alike are signs the font does not have, and what it has for them.
var alike = map[rune]rune{'✓': '√', '✔': '√', '☑': '√', '✗': '×', '✘': '×', '☐': '○', '│': '|', '\t': ' '}

// printable swaps what the font cannot draw (emoji, Chinese...) for "?", so a
// gap is seen rather than silently left out.
func printable(s string) string {
	var buf sfnt.Buffer
	return strings.Map(func(r rune) rune {
		if same, ok := alike[r]; ok {
			return same
		}
		if r == '\n' {
			return r
		}
		if r == '\r' || r == 0x200d || r == 0xfe0f { // joins emoji: nothing to see
			return -1
		}
		if i, err := glyphs.GlyphIndex(&buf, r); err != nil || i == 0 {
			return '?'
		}
		return r
	}, s)
}

func plural(n int32, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// doc is a page being written: one table whose rows never split.
type doc struct {
	*fpdf.Fpdf
	columns  [4]string // the table's: what, how many, each, together
	pictures int       // put in so far
}

// newDoc starts an A4 document. foot: at the left of every page's foot, where
// the page's number is on the right.
func newDoc(title, foot string, at time.Time) *doc {
	d := &doc{Fpdf: fpdf.New("P", "mm", "A4", "")}
	d.AddUTF8FontFromBytes("Geist", "", regular)
	d.AddUTF8FontFromBytes("Geist", "B", semiBold)
	d.SetMargins(margin, margin, margin)
	d.SetAutoPageBreak(true, bottom)
	d.AliasNbPages("{pages}")
	d.SetCreationDate(at)
	d.SetModificationDate(at)
	d.SetProducer("a09f", true)
	d.SetTitle(title, true)
	d.SetFooterFunc(func() {
		d.SetY(-14)
		d.font("", 8)
		d.grey()
		d.CellFormat(width/2, 5, foot, "", 0, "L", false, 0, "")
		// Set by the width of the stand-in for the number of pages: make up for it.
		d.SetX(d.GetX() + d.GetStringWidth("{pages}") - d.GetStringWidth("2"))
		d.CellFormat(width/2, 5, fmt.Sprintf("Page %d of {pages}", d.PageNo()), "", 0, "R", false, 0, "")
	})
	d.AddPage()
	return d
}

func (d *doc) bytes() ([]byte, error) {
	var out bytes.Buffer
	if err := d.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// total is the line under the table.
func (d *doc) total(label, amount string) {
	if d.left() < 18 {
		d.AddPage()
	}
	d.Ln(2.5)
	d.font("B", 12)
	d.ink()
	d.CellFormat(width-2*colNum, 7, label, "", 0, "L", false, 0, "")
	d.CellFormat(2*colNum, 7, amount, "", 1, "R", false, 0, "")
}

func (d *doc) note(s string) {
	if s == "" {
		return
	}
	d.heading("Note")
	d.MultiCell(width, 5.4, printable(s), "", "L", false)
}

func (d *doc) font(style string, size float64) { d.SetFont("Geist", style, size) }
func (d *doc) ink()                            { d.SetTextColor(20, 24, 28) }
func (d *doc) grey()                           { d.SetTextColor(95, 103, 112) }

// left is how far down the page can still be written.
func (d *doc) left() float64 { return 297 - bottom - d.GetY() }

func (d *doc) rule() {
	d.SetDrawColor(205, 210, 215)
	d.Line(margin, d.GetY(), margin+width, d.GetY())
}

func (d *doc) tableHead() {
	d.font("B", 9)
	d.grey()
	d.CellFormat(colPt, 7, d.columns[0], "", 0, "L", false, 0, "")
	d.CellFormat(colQty, 7, d.columns[1], "", 0, "R", false, 0, "")
	d.CellFormat(colNum, 7, d.columns[2], "", 0, "R", false, 0, "")
	d.CellFormat(colNum, 7, d.columns[3], "", 1, "R", false, 0, "")
	d.rule()
}

// row is a line of the table; a long name wraps, and a row never splits
// between pages.
func (d *doc) row(name, qty, each, paid string) {
	d.font("", 10)
	names := d.SplitText(printable(name), colPt-3)
	h := float64(len(names))*rowH + 3
	if d.left() < h {
		d.AddPage()
		d.tableHead()
		d.font("", 10)
	}
	y := d.GetY()
	d.ink()
	for i, n := range names {
		d.SetXY(margin, y+1.5+float64(i)*rowH)
		d.CellFormat(colPt, rowH, n, "", 0, "L", false, 0, "")
	}
	d.SetXY(margin+colPt, y+1.5)
	d.CellFormat(colQty, rowH, qty, "", 0, "R", false, 0, "")
	d.grey()
	d.CellFormat(colNum, rowH, each, "", 0, "R", false, 0, "")
	d.ink()
	d.CellFormat(colNum, rowH, paid, "", 0, "R", false, 0, "")
	d.SetXY(margin, y+h)
	d.rule()
}

func (d *doc) heading(s string) {
	if d.left() < 20 {
		d.AddPage()
	}
	d.Ln(7)
	d.font("B", 11)
	d.ink()
	d.CellFormat(width, 6, s, "", 1, "L", false, 0, "")
	d.font("", 10)
}
