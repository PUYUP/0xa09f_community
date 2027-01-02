package httpapi

import (
	"archive/zip"
	"cmp"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/imaging"
	"a09f/api/internal/paper"
	"a09f/api/internal/store"
)

// An item's whole history: read on the site from the first entry on (story),
// and exported by the workshop's people, as a PDF to print or hand over, or
// as a ZIP with that PDF, every photo and file, and the data.
//
// An export is either what visitors see, or (?private=1) that and what only
// the workshop's people see: whose it is, its prices, costs, estimates,
// invoices and documents. The first is made by looking at the item as a
// visitor does (asVisitor), so nothing has to be taken out afterwards.

const (
	storyPageSize = 20
	exportsAtOnce = 2       // they hold many photos at a time
	exportPhotos  = 400     // in one PDF; the ZIP has them all
	exportBytes   = 2 << 30 // of photos and files in one ZIP
	exportTime    = 5 * time.Minute
)

// storyEntries are entries from the first one on.
func (s *Server) storyEntries(c *gin.Context, ac assetCtx, skip, size int32) ([]logEntryResponse, error) {
	rows, err := s.q.ListAssetLogFromStart(c.Request.Context(), store.ListAssetLogFromStartParams{AssetID: ac.a.ID, Skip: skip, MaxRows: size})
	if err != nil {
		return nil, err
	}
	same := make([]store.ListAssetLogPageRow, 0, len(rows))
	for _, r := range rows {
		same = append(same, store.ListAssetLogPageRow(r))
	}
	return s.logEntries(c, ac, same)
}

// GET /v1/assets/:id/story?part=2: its logbook from the start, a part at a
// time; the last part also has what was measured.
func (s *Server) itemStory(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	ctx := c.Request.Context()
	total, err := s.q.CountAssetLog(ctx, store.CountAssetLogParams{AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	parts := max((total+storyPageSize-1)/storyPageSize, 1)
	part := int32(1)
	if asked := c.Query("part"); asked != "" {
		n, err := strconv.ParseInt(asked, 10, 32)
		if err != nil || n < 1 || int32(n) > parts {
			apiError(c, http.StatusNotFound, "not_found", "There is no such part.")
			return
		}
		part = int32(n)
	}
	entries, err := s.storyEntries(c, ac, (part-1)*storyPageSize, storyPageSize)
	if err != nil {
		internalError(c, err)
		return
	}
	sheets := []readingSheet{}
	if part == parts {
		if sheets, err = s.readingSheets(ctx, ac.a.ID); err != nil {
			internalError(c, err)
			return
		}
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"entries": entries, "part": part, "parts": parts, "total": total, "sheets": sheets})
}

// ---- gathering it ---------------------------------------------------------------------------

type itemHistory struct {
	ExportedAt time.Time          `json:"exported_at"`
	Private    bool               `json:"private"` // with what only the workshop's people see
	Item       assetResponse      `json:"item"`
	Log        []logEntryResponse `json:"log"` // the oldest first
	Readings   []readingSheet     `json:"readings"`
	Checklists []checklist        `json:"checklists"`
	Bags       []bag              `json:"bags,omitempty"` // vehicles, private
	SentOut    []sentOut          `json:"sent_out,omitempty"`
	Files      []exportedFile     `json:"files,omitempty"` // in the ZIP
}

type exportedFile struct {
	Path    string `json:"path"`
	EntryID int64  `json:"entry_id,omitempty"` // of this entry; absent: of the item
	Caption string `json:"caption,omitempty"`
	URL     string `json:"url"`

	at time.Time
}

// asVisitor is the same item for someone who is not one of its people.
func (ac assetCtx) asVisitor() assetCtx {
	ac.role, ac.user, ac.canEdit, ac.canDelete, ac.canSeeOwner = "", authn.Principal{}, false, false, false
	return ac
}

func (s *Server) itemHistory(c *gin.Context, ac assetCtx, private bool) (itemHistory, error) {
	ctx := c.Request.Context()
	h := itemHistory{ExportedAt: time.Now().UTC(), Private: private, Item: s.toAssetResponse(ac.a)}
	if !private {
		ac = ac.asVisitor()
	}
	ac.withOwner(&h.Item, ac.a)
	if err := s.withIdentity(ctx, ac, &h.Item, ac.a); err != nil {
		return h, err
	}
	if ac.w != nil {
		h.Item.Workshop = &assetWorkshop{Slug: ac.w.Slug, Name: ac.w.Name, Visibility: ac.w.Visibility}
	}
	if err := s.withService(ctx, &h.Item, ac.a); err != nil {
		return h, err
	}
	if err := s.withOdometer(c, &h.Item, ac.a); err != nil {
		return h, err
	}
	if err := s.withOriginality(ctx, ac, &h.Item); err != nil {
		return h, err
	}
	if err := s.withPieces(ctx, ac, &h.Item); err != nil {
		return h, err
	}
	if ac.canSeeOwner && isVehicle(ac.a.Field, ac.a.Kind) {
		var err error
		if h.Bags, err = s.bags(ctx, ac.a.ID, 0); err != nil {
			return h, err
		}
		if h.SentOut, err = s.sentOut(ctx, ac.a.ID); err != nil {
			return h, err
		}
	}
	if hasJobs(ac.a.Kind) {
		if err := s.withJobs(ctx, &h.Item, ac); err != nil {
			return h, err
		}
	}
	tags, err := s.q.ListContentTags(ctx, ac.a.ContentID)
	if err != nil {
		return h, err
	}
	for _, t := range tags {
		h.Item.Tags = append(h.Item.Tags, tagRef{Name: t.Name, Label: t.Label, Manual: t.Manual})
	}
	photos, err := s.q.ListAssetPhotos(ctx, ac.a.ID)
	if err != nil {
		return h, err
	}
	for _, p := range photos {
		h.Item.Photos = append(h.Item.Photos, assetPhotoResponse{ID: p.ID, URL: s.store.URL(p.Key), ThumbURL: s.store.URL(p.ThumbKey), Width: p.Width, Height: p.Height, Caption: p.Caption})
	}
	h.Item.PhotoCount = int32(len(photos))
	if ac.a.Kind == "tool" {
		units, err := s.q.ListAssetUnits(ctx, ac.a.ID)
		if err != nil {
			return h, err
		}
		for _, u := range units {
			h.Item.Units = append(h.Item.Units, toUnitResponse(u))
		}
		if h.Item.Calibrations, err = s.calibrations(ctx, ac.a.ID); err != nil {
			return h, err
		}
	}
	if ac.role.Valid() || (ac.w != nil && ac.w.ShowParts) {
		if h.Item.Fitted, err = s.fittedParts(ctx, ac.a.ID, ac.role.Valid()); err != nil {
			return h, err
		}
	}
	docs, err := s.assetDocuments(c, ac)
	if err != nil {
		return h, err
	}
	if ac.canSeeDocuments() {
		h.Item.Documents = &docs
	} else {
		h.Item.Links = publicLinks(docs)
	}
	if ac.a.Kind == "device" && ac.w != nil && ac.role.Valid() {
		invoices, err := s.repairInvoices(ctx, ac.w.ID, ac.a.ID)
		if err != nil {
			return h, err
		}
		estimates, err := s.repairEstimates(ctx, ac.w.ID, ac.a.ID)
		if err != nil {
			return h, err
		}
		h.Item.Invoices, h.Item.Estimates = &invoices, &estimates
	}
	h.Log = []logEntryResponse{}
	for {
		more, err := s.storyEntries(c, ac, int32(len(h.Log)), maxPageLimit)
		if err != nil {
			return h, err
		}
		for _, e := range more {
			e.TopComment, e.BeforeAfter, e.CanEdit, e.Liked = nil, nil, false, false // about the page, not the work
			h.Log = append(h.Log, e)
		}
		if len(more) < maxPageLimit {
			break
		}
	}
	if h.Readings, err = s.readingSheets(ctx, ac.a.ID); err != nil {
		return h, err
	}
	h.Checklists, err = s.itemChecklists(ctx, ac.a.ID)
	return h, err
}

// GET /v1/assets/:id/export?as=pdf|zip&private=1
func (s *Server) exportItem(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	as := c.Query("as")
	switch {
	case !ac.canSeeOwner:
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people can export it.")
		return
	case !hasLogbook(ac.a.Kind):
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	case as != "pdf" && as != "zip":
		apiError(c, http.StatusBadRequest, "invalid", "Choose a PDF or a ZIP.")
		return
	}
	ctx := c.Request.Context()
	select {
	case s.exports <- struct{}{}:
		defer func() { <-s.exports }()
	case <-time.After(20 * time.Second):
		c.Header("Retry-After", "30")
		apiError(c, http.StatusServiceUnavailable, "busy", "Other exports are being made. Please try again in a minute.")
		return
	case <-ctx.Done():
		return
	}
	s.moreTime(c)
	private := c.Query("private") == "1"
	h, err := s.itemHistory(c, ac, private)
	if err != nil {
		internalError(c, err)
		return
	}
	doc, err := paper.WriteHistory(s.historyPaper(ctx, ac, h))
	if err != nil {
		internalError(c, err)
		return
	}
	name := exportName(ac.a.Name, ac.a.ID)
	if private { // not to be handed on by mistake
		name += "-private"
	}
	if as == "pdf" {
		pdfFile(c, name, doc)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`.zip"`)
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Type", "application/zip")
	c.Status(http.StatusOK)
	if err := s.writeZIP(c, name, h, doc); err != nil && ctx.Err() == nil {
		// Too late for an error: cut it off, so that it is not taken for whole.
		slog.Error("export cut off", "asset", ac.a.ID, "err", err)
		panic(http.ErrAbortHandler)
	}
}

// moreTime: an export takes longer than other answers may.
func (s *Server) moreTime(c *gin.Context) {
	if err := http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(exportTime)); err != nil {
		slog.Warn("no more time for an export", "err", err)
	}
}

var notInNames = regexp.MustCompile(`[^a-z0-9]+`)

// exportName is an item's name as a file name.
func exportName(name string, id int64) string {
	out := strings.Trim(notInNames.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	return cmp.Or(out, fmt.Sprintf("item-%d", id))
}

// ---- the ZIP ----------------------------------------------------------------------------------

// fileNames gives every file of an export a name of its own.
type fileNames map[string]int

func (f fileNames) next(name string) string {
	f[name]++
	if f[name] == 1 {
		return name
	}
	ext := path.Ext(name)
	return f.next(fmt.Sprintf("%s-%d%s", strings.TrimSuffix(name, ext), f[name], ext))
}

// exported lists the photos and files an export holds, named by their day.
func (h itemHistory) exported() []exportedFile {
	var out []exportedFile
	names := fileNames{}
	for i, p := range h.Item.Photos {
		out = append(out, exportedFile{Path: fmt.Sprintf("photos/item-%02d.jpg", i+1), Caption: p.Caption, URL: p.URL, at: h.Item.CreatedAt})
	}
	out = append(out, h.vehicleFiles()...)
	perDay := map[string]int{}
	for _, e := range h.Log {
		on := e.WorkedAt.UTC().Format(day)
		for _, p := range e.Photos {
			perDay[on]++
			out = append(out, exportedFile{Path: fmt.Sprintf("photos/%s-%02d.jpg", on, perDay[on]), EntryID: e.ID, Caption: p.Caption, URL: p.URL, at: e.WorkedAt})
		}
		for _, a := range e.Attachments {
			ext := strings.ToLower(path.Ext(a.Name))
			out = append(out, exportedFile{Path: "files/" + names.next(on+"-"+safeAttachmentStorageName(a.Name, ext)), EntryID: e.ID, Caption: a.Name, URL: a.URL, at: e.WorkedAt})
		}
	}
	if h.Item.Documents != nil {
		for _, d := range *h.Item.Documents {
			if d.IsFile {
				out = append(out, exportedFile{Path: "documents/" + names.next(safeFileName(strings.ReplaceAll(d.Title, "/", " ")+".pdf")), Caption: d.Title, URL: d.URL, at: d.CreatedAt})
			}
		}
	}
	return out
}

func (s *Server) writeZIP(c *gin.Context, folder string, h itemHistory, doc []byte) error {
	ctx := c.Request.Context()
	z := zip.NewWriter(c.Writer)
	create := func(name string, at time.Time, method uint16) (io.Writer, error) {
		return z.CreateHeader(&zip.FileHeader{Name: folder + "/" + name, Method: method, Modified: at})
	}
	put := func(name string, data []byte) error {
		w, err := create(name, h.ExportedAt, zip.Deflate)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	h.Files = h.exported()
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	tables := h.tables()
	for _, f := range append([]textFile{{"README.txt", h.readme(tables)}, {"history.pdf", doc}, {"data.json", data}}, tables...) {
		if err := put(f.name, f.data); err != nil {
			return err
		}
	}
	var missing []string
	left := int64(exportBytes)
	for _, f := range h.Files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.moreTime(c)
		n, err := s.zipFile(ctx, create, f, left)
		if errors.Is(err, errNotRead) {
			missing = append(missing, f.Path+"  "+f.URL)
			continue
		}
		if err != nil {
			return err
		}
		left -= n
	}
	if len(missing) > 0 {
		if err := put("NOT-INCLUDED.txt", []byte("These could not be put in. They are here:\n\n"+strings.Join(missing, "\n")+"\n")); err != nil {
			return err
		}
	}
	return z.Close()
}

// errNotRead: a file that is not there, or for which there is no room. The
// rest is still worth having.
var errNotRead = errors.New("not read")

// zipFile copies a stored file into the ZIP. Photos do not get smaller.
func (s *Server) zipFile(ctx context.Context, create func(string, time.Time, uint16) (io.Writer, error), f exportedFile, left int64) (int64, error) {
	key := s.store.Key(f.URL)
	size, err := s.store.Size(ctx, key)
	if err != nil || size > left {
		slog.Warn("not in an export", "key", key, "size", size, "err", err)
		return 0, errNotRead
	}
	in, err := s.store.Open(ctx, key)
	if err != nil {
		slog.Warn("not in an export", "key", key, "err", err)
		return 0, errNotRead
	}
	defer in.Close()
	method := zip.Deflate
	if strings.HasPrefix(f.Path, "photos/") {
		method = zip.Store
	}
	w, err := create(f.Path, f.at, method)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(w, in)
	if err == nil && n != size {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

type textFile struct {
	name string
	data []byte
}

func (h itemHistory) readme(tables []textFile) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\nExported from a09f.com on %s\n\n", h.Item.Name, h.ExportedAt.Format("January 2, 2006"))
	if h.Private {
		b.WriteString("This export has what only the workshop's people see: the owner, prices, costs\nand documents. Do not hand it on as it is.\n\n")
	} else {
		b.WriteString("This export has what visitors see.\n\n")
	}
	b.WriteString("history.pdf       all of it in one document, to read or print\ndata.json         the same as data, for other programs\n")
	about := map[string]string{"readings.csv": "what was measured, for a spreadsheet", "parts.csv": "what was taken out and fitted", "calibrations.csv": "when it was calibrated, and how it was found", "costs.csv": "what it cost", "odometer.csv": "what the odometer showed",
		"originality.csv": "how original its parts are", "removed-parts.csv": "what came off it, bag by bag", "sent-out.csv": "what was sent out for work"}
	for _, t := range tables {
		fmt.Fprintf(&b, "%-17s %s\n", t.name, about[t.name])
	}
	for _, d := range []struct{ name, about string }{{"photos/", "every photo, by the day of the work"}, {"files/", "the files attached to the logbook"}, {"documents/", "manuals and schematics"}} {
		for _, f := range h.Files {
			if strings.HasPrefix(f.Path, d.name) {
				fmt.Fprintf(&b, "%-17s %s\n", d.name, d.about)
				break
			}
		}
	}
	b.WriteString("\nComments and the discussion are not in it.\n")
	return []byte(b.String())
}

// cell keeps a spreadsheet from reading what someone wrote as a formula.
func cell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		if _, number := plainNumber(s); !number {
			return "'" + s
		}
	}
	return s
}

func table(name string, rows [][]string) textFile {
	var b strings.Builder
	b.WriteString("\ufeff") // so that Excel reads it as UTF-8
	w := csv.NewWriter(&b)
	for _, r := range rows {
		for i := range r {
			r[i] = cell(r[i])
		}
		_ = w.Write(r) // to memory: does not fail
	}
	w.Flush()
	return textFile{name, []byte(b.String())}
}

func numberText(f *float64) string {
	if f == nil {
		return ""
	}
	return strconv.FormatFloat(*f, 'f', -1, 64)
}

// tables are the lists a spreadsheet can use; those with nothing in them are
// left out.
func (h itemHistory) tables() []textFile {
	var out []textFile
	rows := [][]string{{"sheet", "place", "reading", "unit", "lowest", "highest", "expected", "before", "after", "before_on", "after_on", "measured_with", "reference", "note"}}
	for _, sh := range h.Readings {
		with := ""
		if sh.Tool != nil {
			with = sh.Tool.ToolName
		}
		for _, r := range sh.Rows {
			rows = append(rows, []string{sh.Name, r.Place, r.Label, r.Unit, numberText(r.Min), numberText(r.Max), r.Expected, r.Before, r.After, sh.BeforeOn, sh.AfterOn, with, r.Reference, r.Note})
		}
	}
	if len(rows) > 1 {
		out = append(out, table("readings.csv", rows))
	}
	rows = [][]string{{"day", "odometer", "unit", "entry"}}
	for _, e := range h.Log {
		if e.Odometer != nil {
			rows = append(rows, []string{e.WorkedAt.UTC().Format(day), fmt.Sprint(e.Odometer.Value), e.Odometer.Unit, e.Title})
		}
	}
	if len(rows) > 1 {
		out = append(out, table("odometer.csv", rows))
	}
	out = append(out, h.tablesOfVehicle()...)
	rows = [][]string{{"day", "part", "part_number", "quantity", "unit", "place", "origin", "taken_out"}}
	for i := len(h.Item.Fitted) - 1; i >= 0; i-- { // the oldest first
		p := h.Item.Fitted[i]
		n, unit := "", ""
		if p.PartName != "" {
			n, unit = p.Quantity.String(), p.Unit
		}
		rows = append(rows, []string{p.WorkedAt.UTC().Format(day), p.PartName, p.PartNumber, n, unit, p.Place, originLabels[p.Origin], p.Removed})
	}
	if len(rows) > 1 {
		out = append(out, table("parts.csv", rows))
	}
	rows = [][]string{{"tool_unit", "serial", "calibrated_on", "due_on", "by", "against", "found", "adjusted", "certificate", "note"}}
	for i := len(h.Item.Calibrations) - 1; i >= 0; i-- { // the oldest first
		k := h.Item.Calibrations[i]
		adjusted := ""
		if k.Adjusted {
			adjusted = "yes"
		}
		var of unitResponse
		for _, u := range h.Item.Units {
			if u.ID == k.UnitID {
				of = u
			}
		}
		rows = append(rows, []string{of.Label, of.Serial, k.CalibratedOn, k.DueOn, k.By, k.Reference, k.Found, adjusted, k.Certificate, k.Note})
	}
	if len(rows) > 1 {
		out = append(out, table("calibrations.csv", rows))
	}
	if h.Item.Costs != nil {
		rows = [][]string{{"day", "kind", "description", "vendor", "amount", "currency"}}
		amount := func(m money) string { return strconv.FormatFloat(float64(m.Amount)/100, 'f', 2, 64) }
		for i := len(h.Item.Costs.Lines) - 1; i >= 0; i-- { // the oldest first
			l := h.Item.Costs.Lines[i]
			a := amount(l.Cost)
			if l.Kind == "money_back" {
				a = "-" + a
			}
			rows = append(rows, []string{l.PaidOn, costLabels[l.Kind], l.Description, l.Vendor, a, l.Cost.Currency})
		}
		for _, k := range h.Item.Costs.Kinds {
			if k.Kind == "stock" {
				for _, t := range k.Total.Totals {
					rows = append(rows, []string{"", costLabels[k.Kind], "", "", amount(t), t.Currency})
				}
			}
		}
		for _, r := range h.Item.Costs.Receipts {
			if r.Shipping != nil {
				rows = append(rows, []string{r.BoughtOn, costLabels["shipping"], "", r.Shop, amount(*r.Shipping), r.Shipping.Currency})
			}
		}
		if len(rows) > 1 {
			out = append(out, table("costs.csv", rows))
		}
	}
	return out
}

// loadPhoto reads a photo for the PDF; nil when it cannot be read.
func (s *Server) loadPhoto(ctx context.Context, address string) []byte {
	data, err := s.store.Get(ctx, s.store.Key(address), imaging.MaxPhotoBytes)
	if err != nil {
		slog.Warn("photo not in an export", "url", address, "err", err)
		return nil
	}
	return data
}
