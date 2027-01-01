package paper

import (
	"bytes"
	"fmt"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"a09f/api/internal/qty"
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
	Quantity qty.Qty
	Unit     string
	Cost     *int64 // for all of them together
}

type Photo struct {
	Name string
	JPEG []byte
}

// WriteReceipt makes the PDF of a receipt: its parts with what each cost, the
// total, and then its photos, one to a page.
func WriteReceipt(r Receipt) ([]byte, error) {
	shop := printable(r.Shop)
	if shop == "" {
		shop = "Purchase receipt"
	}
	day := r.BoughtOn.Format("Jan 2, 2006")
	d := newDoc(fmt.Sprintf("%s, %s", shop, day), "Exported from a09f.com on "+r.ExportedAt.UTC().Format("Jan 2, 2006"), r.ExportedAt)
	d.columns = [4]string{"Part", "Quantity", "Each", "Paid"}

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
		d.row(l.Name, quantity(l.Quantity, l.Unit), one, paid)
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
		d.total("Total", Amount(*r.Total, r.Currency))
		if r.Unpriced > 0 {
			d.font("", 9)
			d.grey()
			d.CellFormat(width, 5, "Not counted: "+plural(r.Unpriced, "part", "parts")+" without a price.", "", 1, "L", false, 0, "")
		}
	}

	d.note(r.Note)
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

	return d.bytes()
}
