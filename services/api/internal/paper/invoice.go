package paper

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"a09f/api/internal/qty"
)

// Invoice is what a customer gets: an invoice, or (Estimate) what it is going
// to cost. Amounts are whole hundredths of Currency.
type Invoice struct {
	Estimate bool
	Number   string // INV-0001, EST-0001
	Workshop string
	LogoPNG  []byte // nil: none
	IssuedOn time.Time
	PaidOn   *time.Time // nil: to be paid

	Customer, Address, Contact string
	Item                       string // the device, or (Vehicle) the car or motorcycle
	Vehicle                    bool

	Currency    string
	Work, Parts []InvoiceLine
	Discount    int64
	Note        string

	// Invoices: until when the work is under warranty, and what that covers.
	WarrantyUntil *time.Time
	WarrantyNote  string
	// Estimates: until when it stands, and what the customer said.
	ValidUntil, ApprovedOn, RefusedOn *time.Time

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
	title := "Invoice"
	if v.Estimate {
		title = "Estimate"
	}
	d := newDoc(fmt.Sprintf("%s %s, %s", title, v.Number, printable(v.Workshop)), v.Number, v.ExportedAt)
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
	d.CellFormat(half-20, 7, title, "", 2, "R", false, 0, "")
	d.font("", 10)
	d.grey()
	d.CellFormat(half-20, 5.2, v.Number, "", 2, "R", false, 0, "")
	d.CellFormat(half-20, 5.2, v.IssuedOn.Format("Jan 2, 2006"), "", 2, "R", false, 0, "")

	y := max(left, d.GetY()) + 8
	end := d.block(margin, y, half-6, "For", v.Customer, v.Address, v.Contact)
	if v.Item != "" {
		what := "Device"
		if v.Vehicle {
			what = "Vehicle"
		}
		end = max(end, d.block(margin+half, y, half, what, v.Item))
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
	on := func(s string, t *time.Time, green bool) {
		if d.grey(); green {
			d.SetTextColor(21, 111, 60)
		}
		if t != nil {
			s += " " + t.Format("Jan 2, 2006")
		}
		d.CellFormat(width, 6, s, "", 1, "R", false, 0, "")
	}
	switch {
	case v.ApprovedOn != nil:
		on("Approved on", v.ApprovedOn, true)
	case v.RefusedOn != nil:
		on("Refused on", v.RefusedOn, false)
	case v.ValidUntil != nil:
		on("Valid until", v.ValidUntil, false)
	case v.Estimate:
	case v.PaidOn != nil:
		on("Paid on", v.PaidOn, true)
	default:
		on("Not paid yet", nil, false)
	}
	d.ink()
	if v.WarrantyUntil != nil || v.WarrantyNote != "" {
		text := v.WarrantyNote
		if v.WarrantyUntil != nil {
			text = strings.TrimSpace("Until " + v.WarrantyUntil.Format("January 2, 2006") + ".\n" + text)
		}
		d.heading("Warranty")
		d.MultiCell(width, 5.4, printable(text), "", "L", false)
	}
	d.note(v.Note)
	if v.Estimate && v.ApprovedOn == nil && v.RefusedOn == nil {
		d.sign()
	}
	return d.bytes()
}

// sign is where the customer says yes on paper.
func (d *doc) sign() {
	if d.left() < 34 {
		d.AddPage()
	}
	d.Ln(8)
	d.font("", 10)
	d.ink()
	d.MultiCell(width, 5.4, "I agree to the work and the prices above.", "", "L", false)
	y := d.GetY() + 15
	d.SetDrawColor(95, 103, 112)
	d.Line(margin, y, margin+width*0.55, y)
	d.Line(margin+width*0.65, y, margin+width, y)
	d.font("", 9)
	d.grey()
	d.SetXY(margin, y+1)
	d.CellFormat(width*0.65, 5, "Name and signature", "", 0, "L", false, 0, "")
	d.CellFormat(width*0.35, 5, "Date", "", 1, "L", false, 0, "")
}
