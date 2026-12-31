// Package receiptpdf writes a purchase receipt as a PDF (A4): the shop, the
// day, its parts with what each cost, the total, and then its photos, one to
// a page.
package receiptpdf

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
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

// Receipt is what goes on paper. Amounts are whole hundredths of Currency.
type Receipt struct {
	Workshop string
	Shop     string
	BoughtOn time.Time
	By       string
	Note     string
	Currency string // "": no price on it

	Lines     []Line
	GoneParts int32 // deleted since; GoneCost still counts
	GoneCost  int64
	Shipping  *int64
	Total     *int64 // nil: not known
	Unpriced  int32  // parts the total leaves out

	Photos []Photo
	// Files that are not in this PDF: attached PDFs, photos that could not be read.
	NotIncluded []string

	ExportedAt time.Time
}

type Line struct {
	Name     string
	Quantity int32
	Cost     *int64 // for all of them together
}

type Photo struct {
	Name string
	JPEG []byte
}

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
	if hundredths%100 == 0 {
		return en.Sprintf("%s %d", currency, hundredths/100)
	}
	return en.Sprintf("%s %d.%02d", currency, hundredths/100, hundredths%100)
}

// each is what one cost; a small part keeps the digits it needs (0.025).
func each(cost int64, n int32, currency string) string {
	unit := float64(cost) / 100 / float64(n)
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

// printable swaps what the font cannot draw (emoji, Chinese...) for "?", so a
// gap is seen rather than silently left out.
func printable(s string) string {
	var buf sfnt.Buffer
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r == '\r' || r == 0x200d || r == 0xfe0f { // joins emoji: nothing to see
			return -1
		}
		if r == '\t' {
			return ' '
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

type doc struct{ *fpdf.Fpdf }

func (d doc) font(style string, size float64) { d.SetFont("Geist", style, size) }
func (d doc) ink()                            { d.SetTextColor(20, 24, 28) }
func (d doc) grey()                           { d.SetTextColor(95, 103, 112) }

// left is how far down the page can still be written.
func (d doc) left() float64 { return 297 - bottom - d.GetY() }

func (d doc) rule() {
	d.SetDrawColor(205, 210, 215)
	d.Line(margin, d.GetY(), margin+width, d.GetY())
}

func (d doc) tableHead() {
	d.font("B", 9)
	d.grey()
	d.CellFormat(colPt, 7, "Part", "", 0, "L", false, 0, "")
	d.CellFormat(colQty, 7, "Quantity", "", 0, "R", false, 0, "")
	d.CellFormat(colNum, 7, "Each", "", 0, "R", false, 0, "")
	d.CellFormat(colNum, 7, "Paid", "", 1, "R", false, 0, "")
	d.rule()
}

// row is a line of the table; a long name wraps, and a row never splits
// between pages.
func (d doc) row(name, qty, each, paid string) {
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

func (d doc) heading(s string) {
	if d.left() < 20 {
		d.AddPage()
	}
	d.Ln(7)
	d.font("B", 11)
	d.ink()
	d.CellFormat(width, 6, s, "", 1, "L", false, 0, "")
	d.font("", 10)
}

// Write makes the PDF.
func Write(r Receipt) ([]byte, error) {
	d := doc{fpdf.New("P", "mm", "A4", "")}
	d.AddUTF8FontFromBytes("Geist", "", regular)
	d.AddUTF8FontFromBytes("Geist", "B", semiBold)
	d.SetMargins(margin, margin, margin)
	d.SetAutoPageBreak(true, bottom)
	d.AliasNbPages("{pages}")
	d.SetCreationDate(r.ExportedAt)
	d.SetModificationDate(r.ExportedAt)
	d.SetProducer("a09f", true)

	shop := printable(r.Shop)
	if shop == "" {
		shop = "Purchase receipt"
	}
	day := r.BoughtOn.Format("Jan 2, 2006")
	d.SetTitle(fmt.Sprintf("%s, %s", shop, day), true)
	d.SetFooterFunc(func() {
		d.SetY(-14)
		d.font("", 8)
		d.grey()
		d.CellFormat(width/2, 5, "Exported from a09f.com on "+r.ExportedAt.UTC().Format("Jan 2, 2006"), "", 0, "L", false, 0, "")
		// Set by the width of the stand-in for the number of pages: make up for it.
		d.SetX(d.GetX() + d.GetStringWidth("{pages}") - d.GetStringWidth("2"))
		d.CellFormat(width/2, 5, fmt.Sprintf("Page %d of {pages}", d.PageNo()), "", 0, "R", false, 0, "")
	})
	d.AddPage()

	d.font("", 10)
	d.grey()
	d.MultiCell(width, 5.4, printable(r.Workshop), "", "L", false)
	d.Ln(1.5)
	d.font("B", 18)
	d.ink()
	d.MultiCell(width, 8.4, shop, "", "L", false)
	d.Ln(1)
	d.font("", 10)
	d.grey()
	bought := "Bought on " + day
	if r.By != "" {
		bought += " · added by " + printable(r.By)
	}
	d.MultiCell(width, 5.4, bought, "", "L", false)
	d.Ln(7)

	d.tableHead()
	for _, l := range r.Lines {
		one, paid := "", "No price"
		if l.Cost != nil {
			paid = Amount(*l.Cost, r.Currency)
			one = each(*l.Cost, l.Quantity, r.Currency)
		}
		d.row(l.Name, en.Sprintf("%d", l.Quantity), one, paid)
	}
	if r.GoneParts > 0 {
		paid := ""
		if r.GoneCost > 0 {
			paid = Amount(r.GoneCost, r.Currency)
		}
		d.row(plural(r.GoneParts, "part", "parts")+" deleted since", "", "", paid)
	}
	if r.Shipping != nil {
		d.row("Shipping and other costs", "", "", Amount(*r.Shipping, r.Currency))
	}
	if r.Total != nil {
		if d.left() < 18 {
			d.AddPage()
		}
		d.Ln(2.5)
		d.font("B", 12)
		d.ink()
		d.CellFormat(width-2*colNum, 7, "Total", "", 0, "L", false, 0, "")
		d.CellFormat(2*colNum, 7, Amount(*r.Total, r.Currency), "", 1, "R", false, 0, "")
		if r.Unpriced > 0 {
			d.font("", 9)
			d.grey()
			d.CellFormat(width, 5, "Not counted: "+plural(r.Unpriced, "part", "parts")+" without a price.", "", 1, "L", false, 0, "")
		}
	}

	if r.Note != "" {
		d.heading("Note")
		d.MultiCell(width, 5.4, printable(r.Note), "", "L", false)
	}
	if len(r.NotIncluded) > 0 {
		d.heading("Files not in this PDF")
		for _, n := range r.NotIncluded {
			d.MultiCell(width, 5.4, printable(n), "", "L", false)
		}
		d.font("", 9)
		d.grey()
		d.MultiCell(width, 5, "Open them on the receipt's page.", "", "L", false)
	}

	for i, p := range r.Photos {
		id := fmt.Sprintf("photo%d", i)
		info := d.RegisterImageOptionsReader(id, fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(p.JPEG))
		if d.Err() {
			return nil, fmt.Errorf("photo %q: %w", p.Name, d.Error())
		}
		d.AddPage()
		d.font("", 9)
		d.grey()
		d.CellFormat(width, 5, d.SplitText(printable(p.Name), width)[0], "", 1, "L", false, 0, "")
		d.Ln(2)
		// As large as the page allows, at its own proportions.
		w, h := width, width*info.Height()/info.Width()
		if room := d.left() - 1; h > room {
			w, h = room*info.Width()/info.Height(), room
		}
		d.ImageOptions(id, margin+(width-w)/2, d.GetY(), w, h, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
	}

	var out bytes.Buffer
	if err := d.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
