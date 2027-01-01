package paper

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"a09f/api/internal/qty"
)

// Invoice is what a customer gets. Amounts are whole hundredths of Currency.
type Invoice struct {
	Number   string // INV-0001
	Workshop string
	LogoPNG  []byte // nil: none
	IssuedOn time.Time
	PaidOn   *time.Time // nil: to be paid

	Customer, Address, Contact string
	Item                       string // the device

	Currency    string
	Work, Parts []InvoiceLine
	Discount    int64
	Note        string

	ExportedAt time.Time
}

type InvoiceLine struct {
	Description string
	Quantity    qty.Qty
	Unit        string
	UnitPrice   int64
}

func (l InvoiceLine) amount() int64 { return l.Quantity.Times(l.UnitPrice) }

// onWhite is the logo as a JPEG: paper is white, and the PDF needs no
// transparency. nil when it cannot be read (the invoice goes without).
func onWhite(logo []byte) []byte {
	src, err := png.Decode(bytes.NewReader(logo))
	if err != nil {
		return nil
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	var out bytes.Buffer
	if jpeg.Encode(&out, dst, &jpeg.Options{Quality: 95}) != nil {
		return nil
	}
	return out.Bytes()
}

// block writes a small heading with lines under it in a column, and returns
// how far down it went.
func (d *doc) block(x, y, w float64, title string, first string, rest ...string) float64 {
	d.SetXY(x, y)
	d.font("B", 9)
	d.grey()
	d.CellFormat(w, 5, title, "", 2, "L", false, 0, "")
	d.font("B", 10)
	d.ink()
	d.MultiCell(w, 5.2, printable(first), "", "L", false)
	d.font("", 10)
	for _, s := range rest {
		if s != "" {
			d.SetX(x)
			d.MultiCell(w, 5.2, printable(s), "", "L", false)
		}
	}
	return d.GetY()
}

// WriteInvoice makes the PDF of an invoice: whose it is, the work and the
// parts, and what is to be paid.
func WriteInvoice(v Invoice) ([]byte, error) {
	const half = width / 2
	d := newDoc(fmt.Sprintf("Invoice %s, %s", v.Number, printable(v.Workshop)), v.Number, v.ExportedAt)
	d.columns = [4]string{"Description", "Quantity", "Price", "Amount"}

	// The workshop on the left, the number and the day on the right.
	x, name := margin, half+20
	if logo := onWhite(v.LogoPNG); logo != nil {
		d.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(logo))
		d.ImageOptions("logo", margin, margin, 16, 16, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
		x, name = margin+20, half
	}
	d.SetXY(x, margin+1)
	d.font("B", 14)
	d.ink()
	d.MultiCell(name, 7, printable(v.Workshop), "", "L", false)
	left := max(d.GetY(), margin+16)
	d.SetXY(margin+half+20, margin+1)
	d.font("B", 14)
	d.CellFormat(half-20, 7, "Invoice", "", 2, "R", false, 0, "")
	d.font("", 10)
	d.grey()
	d.CellFormat(half-20, 5.2, v.Number, "", 2, "R", false, 0, "")
	d.CellFormat(half-20, 5.2, v.IssuedOn.Format("Jan 2, 2006"), "", 2, "R", false, 0, "")

	y := max(left, d.GetY()) + 8
	end := d.block(margin, y, half-6, "For", v.Customer, v.Address, v.Contact)
	if v.Item != "" {
		end = max(end, d.block(margin+half, y, half, "Device", v.Item))
	}
	d.SetXY(margin, end+8)

	d.tableHead()
	var subtotal int64
	group := func(title string, lines []InvoiceLine) {
		if len(lines) == 0 {
			return
		}
		if len(v.Work) > 0 && len(v.Parts) > 0 { // both: say which is which
			if d.left() < 20 {
				d.AddPage()
				d.tableHead()
			}
			d.Ln(1.5)
			d.font("B", 9)
			d.grey()
			d.CellFormat(width, 6, title, "", 1, "L", false, 0, "")
		}
		for _, l := range lines {
			subtotal += l.amount()
			d.row(l.Description, quantity(l.Quantity, l.Unit), Amount(l.UnitPrice, v.Currency), Amount(l.amount(), v.Currency))
		}
	}
	group("Work", v.Work)
	group("Parts", v.Parts)
	if v.Discount > 0 {
		d.row("Discount", "", "", "−"+Amount(v.Discount, v.Currency))
	}
	d.total("Total", Amount(subtotal-v.Discount, v.Currency))
	d.font("B", 10)
	if v.PaidOn != nil {
		d.SetTextColor(21, 111, 60)
		d.CellFormat(width, 6, "Paid on "+v.PaidOn.Format("Jan 2, 2006"), "", 1, "R", false, 0, "")
	} else {
		d.grey()
		d.CellFormat(width, 6, "Not paid yet", "", 1, "R", false, 0, "")
	}
	d.note(v.Note)
	return d.bytes()
}
