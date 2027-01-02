package httpapi

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Readings: what was measured on an item, in sheets ("Tube voltages",
// "Compression"). A line has its limits and two values, before the work and
// after it, each kept as it was written; one that is a plain number is held
// against the limits. Lines for the same thing at several places (a tube, a
// channel, a cylinder) say which.
//
// A sheet is filled in and changed as a whole, like a page of a notebook.
// Whoever sees the item reads it. Ready sheets: reading_templates.go.

const (
	maxSheets    = 40
	maxSheetRows = 200
)

type readingRow struct {
	Place     string   `json:"place,omitempty"` // V1, Left, Cylinder 1
	Label     string   `json:"label"`
	Unit      string   `json:"unit,omitempty"`
	Min       *float64 `json:"min,omitempty"`
	Max       *float64 `json:"max,omitempty"`
	Expected  string   `json:"expected,omitempty"` // when it is not a range: "No ripple", "33.33"
	Before    string   `json:"before,omitempty"`
	After     string   `json:"after,omitempty"`
	Reference string   `json:"reference,omitempty"` // where the limits come from: "Service manual, p. 12"
	Note      string   `json:"note,omitempty"`
	// Held against the limits: ok, low or high; absent when there is nothing
	// to compare.
	BeforeState string `json:"before_state,omitempty"`
	AfterState  string `json:"after_state,omitempty"`
}

type readingSheet struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	Note      string       `json:"note,omitempty"`
	Job       *entryJob    `json:"job,omitempty"`
	Tool      *logTool     `json:"tool,omitempty"` // measured with
	BeforeOn  string       `json:"before_on,omitempty"`
	AfterOn   string       `json:"after_on,omitempty"`
	Version   int32        `json:"version"`
	Out       int          `json:"out"` // lines whose latest value is out of its limits
	Rows      []readingRow `json:"rows"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// plainNumber reads a value that is only a number ("12.4", "12,4", "-3"), as
// the database does (reading_rows.before_value).
func plainNumber(s string) (float64, bool) {
	digits := strings.TrimLeft(s, "+-")
	if len(s)-len(digits) > 1 || digits == "" || strings.Trim(digits, "0123456789.,") != "" {
		return 0, false
	}
	whole, part, cut := strings.Cut(strings.Replace(digits, ",", ".", 1), ".")
	if whole == "" || len(whole) > 12 || (cut && (part == "" || len(part) > 9)) || strings.ContainsAny(part, ".,") {
		return 0, false
	}
	n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	return n, err == nil
}

// stateOf holds a value against its limits.
func stateOf(value string, lo, hi *float64) string {
	n, ok := plainNumber(value)
	if !ok || (lo == nil && hi == nil) {
		return ""
	}
	switch {
	case lo != nil && n < *lo:
		return "low"
	case hi != nil && n > *hi:
		return "high"
	}
	return "ok"
}

func (r *readingRow) judge() {
	r.BeforeState, r.AfterState = stateOf(r.Before, r.Min, r.Max), stateOf(r.After, r.Min, r.Max)
}

// outOf counts the lines whose latest value is out of its limits.
func outOf(rows []readingRow) int {
	n := 0
	for _, r := range rows {
		last := r.BeforeState
		if r.After != "" {
			last = r.AfterState
		}
		if last == "low" || last == "high" {
			n++
		}
	}
	return n
}

func floatOf(f pgtype.Float8) *float64 {
	if !f.Valid {
		return nil
	}
	return &f.Float64
}

func toReadingRow(r store.ReadingRow) readingRow {
	out := readingRow{Place: r.Place, Label: r.Label, Unit: r.Unit, Min: floatOf(r.Min), Max: floatOf(r.Max), Expected: r.Expected,
		Before: r.Before, After: r.After, Reference: r.Reference, Note: r.Note}
	out.judge()
	return out
}

func (s *Server) readingSheets(ctx context.Context, item int64) ([]readingSheet, error) {
	sheets, err := s.q.ListReadingSheets(ctx, item)
	if err != nil || len(sheets) == 0 {
		return []readingSheet{}, err
	}
	rows, err := s.q.ListReadingRows(ctx, item)
	if err != nil {
		return nil, err
	}
	bySheet := map[int64][]readingRow{}
	for _, r := range rows {
		bySheet[r.SheetID] = append(bySheet[r.SheetID], toReadingRow(r))
	}
	out := make([]readingSheet, 0, len(sheets))
	for _, r := range sheets {
		sh := readingSheet{ID: r.ID, Name: r.Name, Note: r.Note, BeforeOn: dayText(r.BeforeOn), AfterOn: dayText(r.AfterOn), Version: r.Version,
			Rows: bySheet[r.ID], UpdatedAt: r.UpdatedAt}
		if sh.Rows == nil {
			sh.Rows = []readingRow{}
		}
		sh.Out = outOf(sh.Rows)
		if r.JobID.Valid {
			sh.Job = &entryJob{ID: r.JobID.Int64, Name: r.JobName}
		}
		if r.WithTool != "" { // id 0: the workshop no longer has it
			sh.Tool = &logTool{ToolID: r.ToolID.Int64, ToolName: r.WithTool}
		}
		out = append(out, sh)
	}
	return out, nil
}

// GET /v1/assets/:id/readings
func (s *Server) listReadings(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	sheets, err := s.readingSheets(c.Request.Context(), ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"sheets": sheets})
}

// ---- changing them ------------------------------------------------------------------------

// loadMeasured is loadAsset for an item the caller can edit that is measured:
// repairs, projects and tools.
func (s *Server) loadMeasured(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, false
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_readings", "Parts have no readings.")
		return ac, false
	}
	return ac, true
}

type sheetInput struct {
	Name     string       `json:"name"`
	Note     string       `json:"note"`
	JobID    int64        `json:"job_id"`  // 0: none
	ToolID   int64        `json:"tool_id"` // 0: not said
	BeforeOn string       `json:"before_on"`
	AfterOn  string       `json:"after_on"`
	Rows     []readingRow `json:"rows"`
	Version  int32        `json:"version"` // when changing: the one that was read
	// When adding, instead of rows: a ready sheet, its lines once per place
	// ("V1", "V2"; absent: its own places); or a sheet of the workshop,
	// without its values.
	Template string   `json:"template"`
	Places   []string `json:"places"`
	CopyID   int64    `json:"copy_id"`

	before, after pgtype.Date
}

// cleanRow tidies a line; the message says what is wrong with it.
func cleanRow(r readingRow) (readingRow, string) {
	for _, f := range []struct {
		text *string
		max  int
		what string
	}{{&r.Place, 60, "Where it is measured"}, {&r.Label, 120, "What is measured"}, {&r.Unit, 20, "A unit"}, {&r.Expected, 120, "What is expected"},
		{&r.Before, 40, "A value"}, {&r.After, 40, "A value"}, {&r.Reference, 200, "A reference"}, {&r.Note, 300, "A note"}} {
		t, ok := oneLine(*f.text, f.max)
		if !ok {
			return r, fmt.Sprintf("%s can be at most %d characters.", f.what, f.max)
		}
		*f.text = t
	}
	if r.Label == "" {
		return r, "Each line needs a name for what is measured."
	}
	for _, l := range []*float64{r.Min, r.Max} {
		if l != nil && (math.IsNaN(*l) || math.Abs(*l) > 1e12) {
			return r, fmt.Sprintf("%s: a limit is a number.", r.Label)
		}
	}
	if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
		return r, fmt.Sprintf("%s: the lowest value is above the highest.", r.Label)
	}
	r.BeforeState, r.AfterState = "", ""
	return r, ""
}

// dayOr reads an optional day, and the day of values that have none: today.
func dayOr(given string, has bool, now time.Time) (pgtype.Date, string) {
	if given == "" {
		return pgtype.Date{Time: now, Valid: has}, ""
	}
	t, err := time.Parse(day, given)
	if err != nil || t.Year() < 1900 || t.After(now.Add(24*time.Hour)) {
		return pgtype.Date{}, "A day of measuring cannot be in the future."
	}
	return pgtype.Date{Time: t, Valid: true}, ""
}

func (in *sheetInput) clean(now time.Time) string {
	var ok bool
	if in.Name, ok = oneLine(in.Name, 120); !ok || in.Name == "" {
		return "Give the sheet a name, at most 120 characters."
	}
	in.Note = strings.TrimSpace(plainSpaces(strings.ReplaceAll(in.Note, "\r\n", "\n")))
	if len([]rune(in.Note)) > 2000 || strings.ContainsRune(in.Note, 0) {
		return "The note can be at most 2000 characters."
	}
	if len(in.Rows) == 0 {
		return "Add at least one line: what is measured."
	}
	if len(in.Rows) > maxSheetRows {
		return fmt.Sprintf("A sheet can have at most %d lines.", maxSheetRows)
	}
	var before, after bool
	for i := range in.Rows {
		var msg string
		if in.Rows[i], msg = cleanRow(in.Rows[i]); msg != "" {
			return msg
		}
		before, after = before || in.Rows[i].Before != "", after || in.Rows[i].After != ""
	}
	var msg string
	if in.before, msg = dayOr(in.BeforeOn, before, now); msg != "" {
		return msg
	}
	in.after, msg = dayOr(in.AfterOn, after, now)
	return msg
}

// measuredWith is the tool a sheet names (0: none).
func (s *Server) measuredWith(c *gin.Context, ac assetCtx, id int64) (pgtype.Int8, bool) {
	if id == 0 {
		return pgtype.Int8{}, true
	}
	if ids, ok := toolList(c, []int64{id}, ac.a.ID); !ok || len(ids) != 1 {
		return pgtype.Int8{}, false
	}
	var ws int64
	if ac.w != nil {
		ws = ac.w.ID
	}
	_, err := s.q.GetWorkshopTool(c.Request.Context(), store.GetWorkshopToolParams{ID: id, WorkshopID: pgInt8(ws)})
	if isNotFound(err) {
		apiError(c, http.StatusBadRequest, "unknown_tool", "Choose a tool of this workshop.")
		return pgtype.Int8{}, false
	}
	if err != nil {
		internalError(c, err)
		return pgtype.Int8{}, false
	}
	return pgInt8(id), true
}

func toFloat8(f *float64) pgtype.Float8 {
	if f == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *f, Valid: true}
}

func saveRows(ctx context.Context, q *store.Queries, sheet int64, rows []readingRow) error {
	for i, r := range rows {
		if err := q.AddReadingRow(ctx, store.AddReadingRowParams{SheetID: sheet, Position: int32(i), Place: r.Place, Label: r.Label, Unit: r.Unit,
			Min: toFloat8(r.Min), Max: toFloat8(r.Max), Expected: r.Expected, Before: r.Before, After: r.After, Reference: r.Reference, Note: r.Note}); err != nil {
			return err
		}
	}
	return nil
}

// startRows fills a new sheet from a ready one or from one of the workshop's.
func (s *Server) startRows(c *gin.Context, ac assetCtx, in *sheetInput) bool {
	switch {
	case in.Template != "":
		i := slices.IndexFunc(readingTemplates, func(t readingTemplate) bool { return t.ID == in.Template && t.fits(ac.a) })
		if i < 0 {
			apiError(c, http.StatusBadRequest, "unknown_template", "Choose a sheet for this kind of item.")
			return false
		}
		if t := readingTemplates[i]; in.Name == "" {
			in.Name = t.Name
		}
		in.Rows = readingTemplates[i].rows(in.Places)
	case in.CopyID != 0:
		if ac.w == nil {
			apiError(c, http.StatusBadRequest, "unknown_sheet", "That sheet is not in this workshop.")
			return false
		}
		rows, err := s.q.CopyableReadingRows(c.Request.Context(), store.CopyableReadingRowsParams{ID: in.CopyID, WorkshopID: ac.w.ID, Field: ac.a.Field})
		if err != nil {
			internalError(c, err)
			return false
		}
		if len(rows) == 0 {
			apiError(c, http.StatusBadRequest, "unknown_sheet", "That sheet is not in this workshop, or is for the other field of work.")
			return false
		}
		in.Rows = nil
		for _, r := range rows {
			row := toReadingRow(r)
			row.Before, row.After, row.Note = "", "", ""
			in.Rows = append(in.Rows, row)
		}
	}
	return true
}

// readSheet reads and checks a sheet as sent, with its job and tool.
func (s *Server) readSheet(c *gin.Context, adding bool) (ac assetCtx, in sheetInput, job, tool pgtype.Int8, ok bool) {
	if ac, ok = s.loadMeasured(c); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, job, tool, false
	}
	if adding && !s.startRows(c, ac, &in) {
		return ac, in, job, tool, false
	}
	if msg := in.clean(time.Now()); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return ac, in, job, tool, false
	}
	if job, ok = s.chosenJob(c, ac, in.JobID); !ok {
		return
	}
	tool, ok = s.measuredWith(c, ac, in.ToolID)
	return
}

// POST /v1/assets/:id/readings
func (s *Server) addReadings(c *gin.Context) {
	ac, in, job, tool, ok := s.readSheet(c, true)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time, for the limit
			return err
		}
		n, err := q.CountReadingSheets(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxSheets {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("An item can have at most %d sheets of readings.", maxSheets))
			return errHandled{}
		}
		sh, err := q.AddReadingSheet(ctx, store.AddReadingSheetParams{AssetID: ac.a.ID, JobID: job, ToolID: tool, Name: in.Name, Note: in.Note,
			BeforeOn: in.before, AfterOn: in.after, CreatedBy: pgInt8(ac.user.UserID)})
		if err != nil {
			return err
		}
		id = sh.ID
		if err := saveRows(ctx, q, id, in.Rows); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

func sheetNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "That sheet of readings is no longer on this item.")
}

// PUT /v1/assets/:id/readings/:sheet_id: the whole sheet. 409 when someone
// else saved it since it was read.
func (s *Server) updateReadings(c *gin.Context) {
	ac, in, job, tool, ok := s.readSheet(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	id := idParam(c, "sheet_id")
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetReadingSheet(ctx, store.GetReadingSheetParams{ID: id, AssetID: ac.a.ID}); isNotFound(err) {
			sheetNotFound(c)
			return errHandled{}
		} else if err != nil {
			return err
		}
		n, err := q.SetReadingSheet(ctx, store.SetReadingSheetParams{ID: id, AssetID: ac.a.ID, Version: in.Version, JobID: job, ToolID: tool,
			Name: in.Name, Note: in.Note, BeforeOn: in.before, AfterOn: in.after})
		if err != nil {
			return err
		}
		if n == 0 {
			apiError(c, http.StatusConflict, "changed", "Someone else changed this sheet meanwhile. Reload the page to see it, then enter yours again.")
			return errHandled{}
		}
		if err := q.ClearReadingRows(ctx, id); err != nil {
			return err
		}
		if err := saveRows(ctx, q, id, in.Rows); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusOK, gin.H{"version": in.Version + 1})
	}
}

// DELETE /v1/assets/:id/readings/:sheet_id
func (s *Server) deleteReadings(c *gin.Context) {
	ac, ok := s.loadMeasured(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteReadingSheet(c.Request.Context(), store.DeleteReadingSheetParams{ID: idParam(c, "sheet_id"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		sheetNotFound(c)
		return
	}
	c.Status(http.StatusNoContent)
}

// ownStart is a sheet or checklist of the workshop to start a new one from.
type ownStart struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Rows int32  `json:"rows"`
	Item string `json:"item"`
}

// GET /v1/assets/:id/readings/start: what a new sheet can start from, for
// this kind of item: ready ones, and the workshop's own.
func (s *Server) readingStarts(c *gin.Context) {
	ac, ok := s.loadMeasured(c)
	if !ok {
		return
	}
	ready := []readingTemplate{}
	for _, t := range readingTemplates {
		if t.fits(ac.a) {
			ready = append(ready, t)
		}
	}
	own := []ownStart{}
	if ac.w != nil {
		rows, err := s.q.ListOwnReadingSheets(c.Request.Context(), store.ListOwnReadingSheetsParams{WorkshopID: ac.w.ID, Field: ac.a.Field})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, r := range rows {
			own = append(own, ownStart{ID: r.ID, Name: r.Name, Rows: r.Rows, Item: r.ItemName})
		}
	}
	c.JSON(http.StatusOK, gin.H{"templates": ready, "own": own})
}
