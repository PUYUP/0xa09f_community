package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// A device's or tool's logbook: dated entries of what was done or found,
// optionally with a repair status change (devices). Read by whoever can see
// the item, written by the workshop's members; an entry is changed or
// removed by its author or a workshop admin.

const maxLogBody = 5000

type logEntryResponse struct {
	ID        int64     `json:"id"`
	Body      string    `json:"body"`
	Status    *string   `json:"status,omitempty"` // the new repair status, when the entry changed it
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	By        string    `json:"by"`
	CanEdit   bool      `json:"can_edit"`
}

func hasLogbook(kind string) bool { return kind == "device" || kind == "tool" }

func byLabel(name, handle string) string {
	if name == "" && handle != "" {
		return "@" + handle
	}
	return name
}

// canManageEntry: the entry's author (still able to edit the item), or
// anyone who may delete anything in the workshop.
func (ac assetCtx) canManageEntry(createdBy pgtype.Int8) bool {
	if !ac.canEdit {
		return false
	}
	admin := ac.w == nil || ac.role.Can(workshop.EditSettings)
	return admin || (createdBy.Valid && createdBy.Int64 == ac.user.UserID)
}

func cleanLogBody(s string) (string, string) {
	s = strings.TrimSpace(s)
	if strings.ContainsRune(s, 0) {
		return "", "The text contains characters that cannot be stored."
	}
	if len([]rune(s)) > maxLogBody {
		return "", "A logbook entry can be at most 5000 characters."
	}
	return s, ""
}

// assetLog is the item's logbook for its detail response.
func (s *Server) assetLog(c *gin.Context, ac assetCtx) ([]logEntryResponse, error) {
	rows, err := s.q.ListAssetLog(c.Request.Context(), ac.a.ID)
	if err != nil {
		return nil, err
	}
	out := make([]logEntryResponse, 0, len(rows))
	for _, r := range rows {
		e := logEntryResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
			By: byLabel(r.ByName, r.ByHandle), CanEdit: ac.canManageEntry(r.CreatedBy)}
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		out = append(out, e)
	}
	return out, nil
}

func logEntryIDParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("entry_id"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
		return 0, false
	}
	return id, true
}

// POST /v1/assets/:id/log {body, status}
func (s *Server) addAssetLogEntry(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Only devices and tools have a logbook.")
		return
	}
	var in struct {
		Body   string `json:"body"`
		Status string `json:"status"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	// A status that is not a change is no change.
	var status pgtype.Text
	if in.Status != "" && (ac.a.Kind != "device" || !deviceStatuses[in.Status]) {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a repair status.")
		return
	}
	if in.Status != "" && (!ac.a.Status.Valid || ac.a.Status.String != in.Status) {
		status = pgtype.Text{String: in.Status, Valid: true}
	}
	if body == "" && !status.Valid {
		apiError(c, http.StatusBadRequest, "empty", "Write what you did or found, or change the status.")
		return
	}
	ctx := c.Request.Context()
	var e store.AssetLogEntry
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		var err error
		if status.Valid {
			if err = q.SetAssetStatus(ctx, store.SetAssetStatusParams{ID: ac.a.ID, Status: status}); err != nil {
				return err
			}
		} else if err = q.TouchAsset(ctx, ac.a.ID); err != nil {
			return err
		}
		e, err = q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{
			AssetID: ac.a.ID, Body: body, Status: status, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
		})
		return err
	})
	if err != nil {
		internalError(c, err)
		return
	}
	resp := logEntryResponse{ID: e.ID, Body: e.Body, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt, CanEdit: true}
	if e.Status.Valid {
		resp.Status = &e.Status.String
	}
	c.JSON(http.StatusCreated, resp)
}

// loadLogEntry is loadAsset plus :entry_id, for its author or an admin.
func (s *Server) loadLogEntry(c *gin.Context) (assetCtx, store.AssetLogEntry, bool) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return ac, store.AssetLogEntry{}, false
	}
	id, ok := logEntryIDParam(c)
	if !ok {
		return ac, store.AssetLogEntry{}, false
	}
	e, err := s.q.GetAssetLogEntry(c.Request.Context(), store.GetAssetLogEntryParams{ID: id, AssetID: ac.a.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		apiError(c, http.StatusNotFound, "not_found", "Logbook entry not found.")
		return ac, e, false
	}
	if err != nil {
		internalError(c, err)
		return ac, e, false
	}
	if !ac.canManageEntry(e.CreatedBy) {
		apiError(c, http.StatusForbidden, "forbidden", "Only its author or a workshop admin can change this entry.")
		return ac, e, false
	}
	return ac, e, true
}

// PATCH /v1/assets/:id/log/:entry_id {body}
func (s *Server) updateAssetLogEntry(c *gin.Context) {
	ac, e, ok := s.loadLogEntry(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	if msg == "" && body == "" && !e.Status.Valid {
		msg = "Write what you did or found."
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	u, err := s.q.UpdateAssetLogEntry(c.Request.Context(), store.UpdateAssetLogEntryParams{ID: e.ID, AssetID: ac.a.ID, Body: body})
	if err != nil {
		internalError(c, err)
		return
	}
	resp := logEntryResponse{ID: u.ID, Body: u.Body, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, CanEdit: true}
	if u.Status.Valid {
		resp.Status = &u.Status.String
	}
	c.JSON(http.StatusOK, resp)
}

// DELETE /v1/assets/:id/log/:entry_id (the repair status stays as it is)
func (s *Server) deleteAssetLogEntry(c *gin.Context) {
	ac, e, ok := s.loadLogEntry(c)
	if !ok {
		return
	}
	if _, err := s.q.DeleteAssetLogEntry(c.Request.Context(), store.DeleteAssetLogEntryParams{ID: e.ID, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type workshopLogResponse struct {
	ID            int64     `json:"id"`
	Body          string    `json:"body"`
	Status        *string   `json:"status,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	By            string    `json:"by"`
	AssetID       int64     `json:"asset_id"`
	AssetKind     string    `json:"asset_kind"`
	AssetName     string    `json:"asset_name"`
	CoverThumbURL *string   `json:"cover_thumb_url"`
}

// GET /v1/workshops/:slug/log: the latest logbook entries, for the feed.
// Devices and tools only, so whoever can see the workshop can see them.
func (s *Server) listWorkshopLog(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	rows, err := s.q.ListWorkshopLog(c.Request.Context(), store.ListWorkshopLogParams{
		WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}, MaxRows: 20,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]workshopLogResponse, 0, len(rows))
	for _, r := range rows {
		e := workshopLogResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, By: byLabel(r.ByName, r.ByHandle),
			AssetID: r.AssetID, AssetKind: r.AssetKind, AssetName: r.AssetName}
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			e.CoverThumbURL = &u
		}
		out = append(out, e)
	}
	c.JSON(http.StatusOK, gin.H{"entries": out})
}
