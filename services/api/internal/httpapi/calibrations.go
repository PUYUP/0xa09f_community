package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Calibrations of a tool's units: when it was done, by whom and against what,
// how it was found, and when the next one is due. Whoever sees the tool sees
// them, like its condition: they say what its readings are worth. What was
// measured is a sheet of readings of the tool (as found, as left).
//
// A tool past its date shows in the list of tools, and two weeks before the
// next one is due its workshop is told once (package calibration).

const (
	maxCalibrationsPerUnit = 200
	calibrationSoon        = 30 * 24 * time.Hour // "due soon"
)

type calibration struct {
	ID           int64     `json:"id"`
	UnitID       int64     `json:"unit_id"`
	CalibratedOn string    `json:"calibrated_on"`
	DueOn        string    `json:"due_on,omitempty"`
	By           string    `json:"by,omitempty"`
	Reference    string    `json:"reference,omitempty"`
	Certificate  string    `json:"certificate,omitempty"`
	Found        string    `json:"found,omitempty"` // within or outside its limits, before anything was changed
	Adjusted     bool      `json:"adjusted,omitempty"`
	Note         string    `json:"note,omitempty"`
	Sheet        *sheetRef `json:"sheet,omitempty"`
	EntryID      int64     `json:"entry_id,omitempty"`
}

type sheetRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func toCalibration(c store.UnitCalibration, sheet string) calibration {
	out := calibration{ID: c.ID, UnitID: c.UnitID, CalibratedOn: dayText(c.CalibratedOn), DueOn: dayText(c.DueOn), By: c.DoneBy, Reference: c.Reference,
		Certificate: c.Certificate, Found: c.Found, Adjusted: c.Adjusted, Note: c.Note, EntryID: c.LogEntryID.Int64}
	if c.SheetID.Valid {
		out.Sheet = &sheetRef{ID: c.SheetID.Int64, Name: sheet}
	}
	return out
}

// calibrationState of a unit: overdue, soon (within 30 days), or "" when it
// is fine, nothing is planned, or it is retired. As calibration_overdue() in
// the database.
func calibrationState(due pgtype.Date, condition string, now time.Time) string {
	if !due.Valid || condition == "retired" {
		return ""
	}
	today := now.UTC().Truncate(24 * time.Hour)
	switch {
	case due.Time.Before(today):
		return "overdue"
	case !due.Time.After(today.Add(calibrationSoon)):
		return "soon"
	}
	return ""
}

func (s *Server) calibrations(ctx context.Context, tool int64) ([]calibration, error) {
	rows, err := s.q.ListCalibrations(ctx, tool)
	if err != nil {
		return nil, err
	}
	out := make([]calibration, 0, len(rows))
	for _, r := range rows {
		out = append(out, toCalibration(store.UnitCalibration{ID: r.ID, UnitID: r.UnitID, CalibratedOn: r.CalibratedOn, DueOn: r.DueOn, DoneBy: r.DoneBy, Reference: r.Reference,
			Certificate: r.Certificate, Found: r.Found, Adjusted: r.Adjusted, Note: r.Note, SheetID: r.SheetID, LogEntryID: r.LogEntryID}, r.Sheet))
	}
	return out, nil
}

type calibrationInput struct {
	CalibratedOn string `json:"calibrated_on"`
	DueOn        string `json:"due_on"` // "": none planned
	By           string `json:"by"`
	Reference    string `json:"reference"`
	Certificate  string `json:"certificate"`
	Found        string `json:"found"`
	Adjusted     bool   `json:"adjusted"`
	Note         string `json:"note"`
	SheetID      int64  `json:"sheet_id"`
	Log          bool   `json:"log"` // when added: an entry in the tool's logbook too

	on  pgtype.Date
	due pgtype.Date
}

func (in *calibrationInput) clean(now time.Time) string {
	for _, f := range []struct {
		to   *string
		most int
		msg  string
	}{
		{&in.By, 120, "Who did it can be at most 120 characters."},
		{&in.Reference, 200, "What it was held against can be at most 200 characters."},
		{&in.Certificate, 80, "A certificate number can be at most 80 characters."},
	} {
		line, ok := oneLine(*f.to, f.most)
		if !ok {
			return f.msg
		}
		*f.to = line
	}
	in.Note = strings.TrimSpace(plainSpaces(strings.ReplaceAll(in.Note, "\r\n", "\n")))
	if len([]rune(in.Note)) > 1000 || strings.ContainsRune(in.Note, 0) {
		return "The note can be at most 1000 characters."
	}
	on, ok := cleanDay(in.CalibratedOn, now)
	if !ok {
		return "Enter the day it was calibrated, not in the future."
	}
	in.on = pgtype.Date{Time: on, Valid: true}
	if in.due, ok = dayAfter(in.DueOn, on.AddDate(0, 0, 1)); !ok {
		return "The next calibration comes after this one."
	}
	if in.Found != "" && in.Found != "within" && in.Found != "outside" {
		return "Say whether it was found within its limits, or leave it open."
	}
	return ""
}

// calibrationEntry is what the tool's logbook says about it.
func calibrationEntry(unit string, in calibrationInput) (title, body string) {
	title = "Calibrated"
	if unit != "" {
		title += ": " + unit
	}
	var lines []string
	if in.By != "" || in.Reference != "" {
		line := "Calibrated"
		if in.By != "" {
			line += " by " + in.By
		}
		if in.Reference != "" {
			line += " against " + in.Reference
		}
		lines = append(lines, line+".")
	}
	found := map[string]string{"within": "Found within its limits", "outside": "Found outside its limits"}[in.Found]
	switch {
	case found != "" && in.Adjusted:
		lines = append(lines, found+", and adjusted.")
	case found != "":
		lines = append(lines, found+".")
	case in.Adjusted:
		lines = append(lines, "Adjusted.")
	}
	if in.Certificate != "" {
		lines = append(lines, "Certificate "+in.Certificate+".")
	}
	if in.Note != "" {
		lines = append(lines, in.Note)
	}
	if in.due.Valid {
		lines = append(lines, "Next calibration due "+dayWords(dayText(in.due))+".")
	}
	if len(lines) == 0 {
		lines = append(lines, "Calibrated.")
	}
	return title, strings.Join(lines, "\n")
}

// readCalibration reads and checks the input; a sheet must be the tool's own.
func (s *Server) readCalibration(c *gin.Context, ac assetCtx) (in calibrationInput, sheet string, ok bool) {
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return in, "", false
	}
	if msg := in.clean(time.Now()); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return in, "", false
	}
	if in.SheetID != 0 {
		r, err := s.q.GetReadingSheet(c.Request.Context(), store.GetReadingSheetParams{ID: in.SheetID, AssetID: ac.a.ID})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "invalid", "That sheet of readings is not one of this tool.")
			return in, "", false
		}
		if err != nil {
			internalError(c, err)
			return in, "", false
		}
		sheet = r.Name
	}
	return in, sheet, true
}

func optionalID(id int64) pgtype.Int8 { return pgtype.Int8{Int64: id, Valid: id != 0} }

// POST /v1/assets/:id/units/:unit_id/calibrations
func (s *Server) addCalibration(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	uid, ok := unitIDParam(c)
	if !ok {
		return
	}
	in, sheet, ok := s.readCalibration(c, ac)
	if !ok {
		return
	}
	ctx, now := c.Request.Context(), time.Now()
	var added store.UnitCalibration
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		u, err := q.GetUnitForCalibration(ctx, store.GetUnitForCalibrationParams{ID: uid, AssetID: ac.a.ID})
		if isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "Unit not found.")
			return errHandled{}
		}
		if err != nil {
			return err
		}
		n, err := q.CountCalibrations(ctx, uid)
		if err != nil {
			return err
		}
		if n >= maxCalibrationsPerUnit {
			apiError(c, http.StatusBadRequest, "too_many", "A unit can have at most 200 calibrations.")
			return errHandled{}
		}
		var entry int64
		if in.Log {
			title, body := calibrationEntry(u.Label, in)
			worked := now // one of today is today's work; an older one is of its day, at noon
			if in.on.Time.Before(now.UTC().Truncate(24 * time.Hour)) {
				worked = in.on.Time.Add(12 * time.Hour)
			}
			e, err := q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{AssetID: ac.a.ID, Body: body, CreatedBy: pgInt8(ac.user.UserID), Title: title,
				WorkedAt: pgtype.Timestamptz{Time: worked, Valid: true}})
			if err != nil {
				return err
			}
			if err := syncTags(ctx, q, e.ContentID, "text", extractTags(body)); err != nil {
				return err
			}
			entry = e.ID
		}
		if added, err = q.AddCalibration(ctx, store.AddCalibrationParams{AssetID: ac.a.ID, UnitID: uid, CalibratedOn: in.on, DueOn: in.due, DoneBy: in.By, Reference: in.Reference,
			Certificate: in.Certificate, Found: in.Found, Adjusted: in.Adjusted, Note: in.Note, SheetID: optionalID(in.SheetID), LogEntryID: optionalID(entry), CreatedBy: pgInt8(ac.user.UserID)}); err != nil {
			return err
		}
		if in.Found != "outside" || in.Adjusted { // found off and left so: it still needs it
			if err := q.CalibratedUnitWorks(ctx, uid); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, toCalibration(added, sheet))
	}
}

// PATCH /v1/assets/:id/calibrations/:cid (all fields are sent). What the
// logbook says about it stays as it was written.
func (s *Server) updateCalibration(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	in, sheet, ok := s.readCalibration(c, ac)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	saved, err := s.q.SetCalibration(ctx, store.SetCalibrationParams{ID: idParam(c, "cid"), AssetID: ac.a.ID, CalibratedOn: in.on, DueOn: in.due, DoneBy: in.By, Reference: in.Reference,
		Certificate: in.Certificate, Found: in.Found, Adjusted: in.Adjusted, Note: in.Note, SheetID: optionalID(in.SheetID)})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Calibration not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	_ = s.q.TouchAsset(ctx, ac.a.ID)
	c.JSON(http.StatusOK, toCalibration(saved, sheet))
}

// DELETE /v1/assets/:id/calibrations/:cid (its entry in the logbook stays)
func (s *Server) deleteCalibration(c *gin.Context) {
	ac, ok := s.loadTool(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteCalibration(c.Request.Context(), store.DeleteCalibrationParams{ID: idParam(c, "cid"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "Calibration not found.")
		return
	}
	_ = s.q.TouchAsset(c.Request.Context(), ac.a.ID)
	c.Status(http.StatusNoContent)
}
