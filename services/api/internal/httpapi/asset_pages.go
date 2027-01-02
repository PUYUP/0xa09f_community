package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// An item's long lists (logbook, its photos, stock history, parts used) come
// a page at a time, newest first. The next page is "older than the last one
// shown" (a cursor), so entries added meanwhile never repeat or skip one;
// the detail response carries the first page and the totals.

const (
	logPageSize       = 20
	logPhotoPageSize  = 24
	stockPageSize     = 20
	partsUsedPageSize = 20
	toolUsesPageSize  = 20
	// limit lets the page refresh what it already shows (after a change) in one call.
	maxPageLimit = 200
)

type pageQuery struct {
	Before int64 `form:"before"` // the last id already shown
	From   int64 `form:"from"`   // logbook: start at this entry (a link to it)
	Limit  int32 `form:"limit"`
	Job    int64 `form:"job"` // logbook: only this job's entries
}

func (q pageQuery) size(def int32) int32 {
	switch {
	case q.Limit <= 0:
		return def
	case q.Limit > maxPageLimit:
		return maxPageLimit
	}
	return q.Limit
}

func bindPage(c *gin.Context) (pageQuery, bool) {
	var q pageQuery
	if c.ShouldBindQuery(&q) != nil || q.Before < 0 || q.From < 0 || q.Job < 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown page.")
		return q, false
	}
	return q, true
}

// logPhotoWithEntry is a logbook photo with the entry it belongs to (the
// Photos tab lists them all and links each to its entry).
type logPhotoWithEntry struct {
	logPhoto
	EntryID        int64     `json:"entry_id"`
	EntryCreatedAt time.Time `json:"entry_created_at"`
}

func (s *Server) logPhotosPage(c *gin.Context, ac assetCtx, before int64, size int32) ([]logPhotoWithEntry, bool, error) {
	rows, err := s.q.ListAssetLogPhotosPage(c.Request.Context(), store.ListAssetLogPhotosPageParams{AssetID: ac.a.ID, Before: before, MaxRows: size + 1})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	out := make([]logPhotoWithEntry, 0, len(rows))
	for _, r := range rows {
		out = append(out, logPhotoWithEntry{
			logPhoto: logPhoto{ID: r.ID, URL: s.store.URL(r.Key), ThumbURL: s.store.URL(r.ThumbKey), Width: r.Width, Height: r.Height, Caption: r.Caption},
			EntryID:  r.EntryID, EntryCreatedAt: r.EntryCreatedAt,
		})
	}
	return out, more, nil
}

// stockMovementResponse gains an id: the cursor for the next page.
func (s *Server) stockPage(c *gin.Context, ac assetCtx, before int64, size int32) ([]stockMovementResponse, bool, error) {
	rows, err := s.q.ListStockMovementsPage(c.Request.Context(), store.ListStockMovementsPageParams{AssetID: ac.a.ID, Before: before, MaxRows: size + 1})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	out := make([]stockMovementResponse, 0, len(rows))
	for _, m := range rows {
		sm := stockMovementResponse{ID: m.ID, Delta: m.Delta, Reason: m.Reason, CreatedAt: m.CreatedAt, By: byLabel(m.ByName, m.ByHandle),
			Cost: toMoney(m.Cost, m.Currency), Shop: m.Shop}
		if m.DeviceID.Valid {
			id := m.DeviceID.Int64
			sm.DeviceID, sm.DeviceName, sm.DeviceKind = &id, m.DeviceName, m.DeviceKind
		}
		if m.ReceiptID.Valid {
			sm.ReceiptID = &m.ReceiptID.Int64
		}
		out = append(out, sm)
	}
	return out, more, nil
}

func (s *Server) partsUsedPage(c *gin.Context, ac assetCtx, before int64, size int32) ([]partUsedResponse, bool, error) {
	rows, err := s.q.ListPartsUsedPage(c.Request.Context(), store.ListPartsUsedPageParams{
		DeviceID: pgtype.Int8{Int64: ac.a.ID, Valid: true}, Before: before, MaxRows: size + 1,
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	out := make([]partUsedResponse, 0, len(rows))
	for _, u := range rows {
		p := partUsedResponse{ID: u.ID, PartID: u.PartID, PartName: u.PartName, Quantity: u.Quantity, Unit: u.Unit,
			Reason: u.Reason, CreatedAt: u.CreatedAt, By: byLabel(u.ByName, u.ByHandle)}
		if u.Currency != "" {
			p.Cost = &money{Amount: u.Cost, Currency: u.Currency}
		}
		out = append(out, p)
	}
	return out, more, nil
}

// GET /v1/assets/:id/log?before=&from=&job=&limit=: a page of the logbook, or
// of one job's entries; total: how many there are in all.
func (s *Server) listAssetLog(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	entries, more, err := s.logPage(c, ac, q.Before, q.From, q.Job, q.size(logPageSize))
	if err != nil {
		internalError(c, err)
		return
	}
	total, err := s.q.CountAssetLog(c.Request.Context(), store.CountAssetLogParams{AssetID: ac.a.ID, JobID: q.Job})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"entries": entries, "has_more": more, "total": total})
}

// GET /v1/assets/:id/log/photos?before=: a page of all the logbook's photos.
func (s *Server) listAssetLogPhotos(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	photos, more, err := s.logPhotosPage(c, ac, q.Before, q.size(logPhotoPageSize))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"photos": photos, "has_more": more})
}

// GET /v1/assets/:id/stock?before=: a page of a part's stock history (members only, like parts).
func (s *Server) listAssetStock(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	if ac.a.Kind != "part" {
		apiError(c, http.StatusBadRequest, "not_a_part", "Only parts have stock.")
		return
	}
	moves, more, err := s.stockPage(c, ac, q.Before, q.size(stockPageSize))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"stock": moves, "has_more": more})
}

// GET /v1/assets/:id/parts-used?before=: a page of the parts that went in (members only).
func (s *Server) listAssetPartsUsed(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	if !ac.role.Valid() {
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people see the parts used.")
		return
	}
	used, more, err := s.partsUsedPage(c, ac, q.Before, q.size(partsUsedPageSize))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"parts_used": used, "has_more": more})
}

// toolUse is one job a tool was used on: a logbook entry of another item.
type toolUse struct {
	ID             int64     `json:"id"`
	EntryID        int64     `json:"entry_id"`
	EntryCreatedAt time.Time `json:"entry_created_at"`
	Excerpt        string    `json:"excerpt"` // the entry's first line
	AssetID        int64     `json:"asset_id"`
	AssetName      string    `json:"asset_name"`
	AssetKind      string    `json:"asset_kind"`
	VehicleType    string    `json:"vehicle_type,omitempty"`
}

func (s *Server) toolUsesPage(c *gin.Context, ac assetCtx, before int64, size int32) ([]toolUse, bool, error) {
	rows, err := s.q.ListToolUsesPage(c.Request.Context(), store.ListToolUsesPageParams{ToolID: ac.a.ID, Members: ac.role.Valid(), Before: before, MaxRows: size + 1})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	out := make([]toolUse, 0, len(rows))
	for _, r := range rows {
		ex := r.EntryBody
		if i := strings.IndexByte(ex, '\n'); i >= 0 {
			ex = ex[:i]
		}
		if rs := []rune(ex); len(rs) > 160 {
			ex = string(rs[:159]) + "…"
		}
		out = append(out, toolUse{ID: r.ID, EntryID: r.EntryID, EntryCreatedAt: r.EntryCreatedAt, Excerpt: ex,
			AssetID: r.AssetID, AssetName: r.AssetName, AssetKind: r.AssetKind, VehicleType: r.VehicleType})
	}
	return out, more, nil
}

// GET /v1/assets/:id/used-in?before=: a page of the jobs a tool was used on.
func (s *Server) listToolUses(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	if ac.a.Kind != "tool" {
		apiError(c, http.StatusBadRequest, "not_a_tool", "Only tools are used in jobs.")
		return
	}
	uses, more, err := s.toolUsesPage(c, ac, q.Before, q.size(toolUsesPageSize))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"used_in": uses, "has_more": more})
}
