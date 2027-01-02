package httpapi

// What came off a vehicle, in numbered bags and boxes: what it is, where on
// the vehicle it was, how many bolts came with it, where it is kept, and what
// is to be done with it. A bag is open until what was in it, or what replaces
// it, is back on, or somebody says why it stays off: so at the end every part
// that is left over has an explanation.
//
// For the workshop's people only, like where anything is kept
// (canSeeOwner). How original a part is can be said with its bag, and is then
// in the list everyone reads (vehicle_originality.go).

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/store"
)

const (
	maxBags      = 2000
	maxBagPhotos = 8
	maxBagNumber = 99_999
)

// bagSides: which one it is, in the words people use for it.
var bagSides = map[string]string{"left": "left", "right": "right", "front": "front", "rear": "rear",
	"front_left": "front left", "front_right": "front right", "rear_left": "rear left", "rear_right": "rear right"}

// bagVerdicts: what is to be done with the part.
var bagVerdicts = map[string]string{"reuse": "Reuse", "refurbish": "Refurbish", "replace": "Replace", "missing": "Missing"}

var bagStates = map[string]string{"off": "Off", "refitted": "Refitted", "left_off": "Stays off"}

type bag struct {
	ID            int64      `json:"id"`
	Number        int32      `json:"number"`
	Name          string     `json:"name"`
	Origin        string     `json:"origin,omitempty"` // where on the vehicle it was
	Side          string     `json:"side,omitempty"`
	FastenerCount int32      `json:"fastener_count,omitempty"`
	Fasteners     string     `json:"fasteners,omitempty"` // "M8×25, 10.9, 22 N·m"
	StoredAt      string     `json:"stored_at,omitempty"`
	Verdict       string     `json:"verdict,omitempty"` // absent: not decided
	Kept          bool       `json:"kept,omitempty"`    // an original that is not used, and not thrown away
	Note          string     `json:"note,omitempty"`
	Job           *entryJob  `json:"job,omitempty"`
	RemovedOn     string     `json:"removed_on"`
	State         string     `json:"state"` // off, refitted, left_off
	StateOn       string     `json:"state_on,omitempty"`
	StateBy       string     `json:"state_by,omitempty"`
	StateWhy      string     `json:"state_why,omitempty"`
	Mark          string     `json:"mark,omitempty"` // how original it is
	MarkYear      int32      `json:"mark_year,omitempty"`
	Out           *bagOut    `json:"out,omitempty"` // it is at a specialist
	Photos        []logPhoto `json:"photos"`
}

type bagOut struct {
	ID         int64  `json:"id"`
	Shop       string `json:"shop"`
	PromisedOn string `json:"promised_on,omitempty"`
	Overdue    bool   `json:"overdue,omitempty"`
}

// bagCounts is what the item's page says about them in a word.
type bagCounts struct {
	Total       int32 `json:"total"`
	Off         int32 `json:"off"` // not back on, and nobody said it stays off
	Sent        int32 `json:"sent"`
	SentOpen    int32 `json:"sent_open"` // shipments with something still out
	SentOverdue int32 `json:"sent_overdue"`
}

// today is the day it is in UTC, as the database counts days.
func today() time.Time { return time.Now().UTC().Truncate(24 * time.Hour) }

func pastDay(d pgtype.Date) bool { return d.Valid && d.Time.Before(today()) }

// bags lists a vehicle's (one: only this one).
func (s *Server) bags(ctx context.Context, item, one int64) ([]bag, error) {
	rows, err := s.q.ListRemovedParts(ctx, store.ListRemovedPartsParams{AssetID: item, One: one})
	if err != nil {
		return nil, err
	}
	photos, err := s.q.ListBagPhotos(ctx, store.ListBagPhotosParams{AssetID: item, One: one})
	if err != nil {
		return nil, err
	}
	of := map[int64][]logPhoto{}
	for _, p := range photos {
		of[p.BagID] = append(of[p.BagID], s.toLogPhoto(logPhotoRow{ID: p.ID, Key: p.Key, ThumbKey: p.ThumbKey, Width: p.Width, Height: p.Height, Caption: p.Caption}))
	}
	out := make([]bag, 0, len(rows))
	for _, r := range rows {
		b := bag{ID: r.ID, Number: r.Number, Name: r.Name, Origin: r.Origin, Side: r.Side, FastenerCount: r.FastenerCount.Int32, Fasteners: r.Fasteners, StoredAt: r.StoredAt,
			Verdict: r.Verdict, Kept: r.Kept, Note: r.Note, RemovedOn: dayText(r.RemovedOn), State: r.State, StateOn: dayText(r.StateOn), StateBy: byLabel(r.StateByName, r.StateByHandle),
			StateWhy: r.StateWhy, Mark: r.Mark, MarkYear: r.MarkYear.Int32, Photos: of[r.ID]}
		if b.Photos == nil {
			b.Photos = []logPhoto{}
		}
		if r.JobID.Valid {
			b.Job = &entryJob{ID: r.JobID.Int64, Name: r.JobName}
		}
		if r.OutID != 0 {
			b.Out = &bagOut{ID: r.OutID, Shop: r.Shop, PromisedOn: dayText(r.PromisedOn), Overdue: pastDay(r.PromisedOn)}
		}
		out = append(out, b)
	}
	return out, nil
}

// where is the place on the vehicle in one line: "Front door, hinge side, left".
func (b bag) where() string { return said(", ", b.Origin, bagSides[b.Side]) }

// withBags adds how many there are, for the workshop's people.
func (s *Server) withBags(ctx context.Context, ac assetCtx, r *assetResponse) error {
	if !ac.canSeeOwner || !isVehicle(ac.a.Field, ac.a.Kind) {
		return nil
	}
	n, err := s.q.CountBags(ctx, ac.a.ID)
	r.Bags = &bagCounts{Total: n.Total, Off: n.Off, Sent: n.Sent, SentOpen: n.SentOpen, SentOverdue: n.SentOverdue}
	return err
}

// loadVehicleWork is loadAsset for a vehicle under repair or being built;
// edit: by someone who can change it, otherwise by its workshop's people.
func (s *Server) loadVehicleWork(c *gin.Context, edit bool) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	switch {
	case !ok:
		return ac, false
	case !isVehicle(ac.a.Field, ac.a.Kind):
		apiError(c, http.StatusBadRequest, "not_a_vehicle", "Only a vehicle has this.")
		return ac, false
	case !edit && !ac.canSeeOwner:
		apiError(c, http.StatusForbidden, "members_only", "Only the workshop's people see this.")
		return ac, false
	}
	return ac, !edit || requireAssetEdit(c, ac)
}

// GET /v1/assets/:id/bags
func (s *Server) listBags(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	all, err := s.bags(ctx, ac.a.ID, 0)
	if err != nil {
		internalError(c, err)
		return
	}
	sent, err := s.sentOut(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	next := int32(1)
	if len(all) > 0 {
		next = min(all[len(all)-1].Number+1, maxBagNumber)
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"bags": all, "sent_out": sent, "next_number": next})
}

// GET /v1/assets/:id/bags/:bag_id
func (s *Server) getBag(c *gin.Context) {
	if ac, ok := s.loadVehicleWork(c, false); ok {
		s.showBag(c, ac, idParam(c, "bag_id"))
	}
}

// GET /v1/assets/:id/bags/numbered/:number: what the code on a label opens.
// Labels can be printed before anything is in the bags; then it is not found.
func (s *Server) getBagNumbered(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, false)
	if !ok {
		return
	}
	n := idParam(c, "number")
	if n == 0 || n > maxBagNumber {
		bagNotFound(c)
		return
	}
	id, err := s.q.BagNumbered(c.Request.Context(), store.BagNumberedParams{AssetID: ac.a.ID, Number: int32(n)})
	if err != nil && !isNotFound(err) {
		internalError(c, err)
		return
	}
	s.showBag(c, ac, id)
}

func (s *Server) showBag(c *gin.Context, ac assetCtx, id int64) {
	if id == 0 {
		bagNotFound(c)
		return
	}
	all, err := s.bags(c.Request.Context(), ac.a.ID, id)
	if err != nil {
		internalError(c, err)
		return
	}
	if len(all) == 0 {
		bagNotFound(c)
		return
	}
	s.peopleJSON(c, http.StatusOK, all[0])
}

func bagNotFound(c *gin.Context) {
	apiError(c, http.StatusNotFound, "not_found", "That bag is no longer on this vehicle's list.")
}

// ---- changing them ------------------------------------------------------------------------

type bagInput struct {
	Number        int32    `json:"number"` // 0: the next one
	Name          string   `json:"name"`
	Origin        string   `json:"origin"`
	Side          string   `json:"side"`
	FastenerCount int32    `json:"fastener_count"` // 0: not counted
	Fasteners     string   `json:"fasteners"`
	StoredAt      string   `json:"stored_at"`
	Verdict       string   `json:"verdict"`
	Kept          bool     `json:"kept"`
	Note          string   `json:"note"`
	JobID         int64    `json:"job_id"`
	RemovedOn     string   `json:"removed_on"` // "": today
	Mark          string   `json:"mark"`       // "": nothing said
	MarkYear      int32    `json:"mark_year"`
	PhotoKeys     []string `json:"photo_keys"` // when added: uploads from the presign endpoint

	removedOn pgtype.Date
}

// clean tidies the input; the field and the message name the first problem.
func (in *bagInput) clean(now time.Time) (string, string) {
	for _, f := range []struct {
		field, name string
		to          *string
		most        int
	}{
		{"name", "name", &in.Name, 120},
		{"origin", "place on the vehicle", &in.Origin, 200},
		{"stored_at", "place it is kept", &in.StoredAt, 120},
	} {
		line, ok := oneLine(*f.to, f.most)
		if !ok {
			return f.field, fmt.Sprintf("The %s can be at most %d characters.", f.name, f.most)
		}
		*f.to = line
	}
	var ok bool
	if in.Fasteners, ok = someLines(in.Fasteners, 500); !ok {
		return "fasteners", "The bolts can be described in at most 500 characters."
	}
	if in.Note, ok = someLines(in.Note, 1000); !ok {
		return "note", "The note can be at most 1000 characters."
	}
	if in.RemovedOn == "" {
		in.RemovedOn = now.UTC().Format(day)
	}
	off, ok := cleanDay(in.RemovedOn, now)
	in.removedOn = pgtype.Date{Time: off, Valid: true}
	switch {
	case in.Name == "":
		return "name", "Say what it is."
	case in.Number < 0 || in.Number > maxBagNumber:
		return "number", "A number is from 1 to 99,999."
	case in.Side != "" && bagSides[in.Side] == "":
		return "side", "Choose which side it was on."
	case in.FastenerCount < 0 || in.FastenerCount > 99_999:
		return "fastener_count", "Count from 1 to 99,999."
	case in.Verdict != "" && bagVerdicts[in.Verdict] == "":
		return "verdict", "Choose whether it is reused, refurbished, replaced or missing."
	case !ok:
		return "removed_on", "Enter the day it came off, not in the future."
	}
	if in.Mark == "" {
		in.MarkYear = 0
		return "", ""
	}
	return cleanMark(in.Mark, in.MarkYear)
}

// someLines tidies a text of several lines; false: longer than most.
func someLines(s string, most int) (string, bool) {
	s = strings.TrimSpace(plainSpaces(strings.ReplaceAll(s, "\r\n", "\n")))
	return s, len([]rune(s)) <= most && !strings.ContainsRune(s, 0)
}

// badField answers that one field of a form is wrong.
func badField(c *gin.Context, field, msg string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": field, "message": msg})
}

func optionalNumber(n int32) pgtype.Int4 { return pgtype.Int4{Int32: n, Valid: n != 0} }

func (s *Server) readBag(c *gin.Context) (ac assetCtx, in bagInput, job pgtype.Int8, ok bool) {
	if ac, ok = s.loadVehicleWork(c, true); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, job, false
	}
	if field, msg := in.clean(time.Now()); msg != "" {
		badField(c, field, msg)
		return ac, in, job, false
	}
	job, ok = s.chosenJob(c, ac, in.JobID)
	return ac, in, job, ok
}

// numberTaken answers when another bag has the number already.
func numberTaken(c *gin.Context, err error, n int32) error {
	if isUniqueViolation(err) {
		badField(c, "number", fmt.Sprintf("There is a bag %d on this vehicle already.", n))
		return errHandled{}
	}
	return err
}

// mark says how original the part in a bag is, or takes it back. was: the
// bag's name until now.
func (in bagInput) mark(ctx context.Context, q *store.Queries, ac assetCtx, bag int64, was string) error {
	if in.Mark == "" {
		return q.UnmarkBag(ctx, bag)
	}
	return q.MarkBag(ctx, store.MarkBagParams{AssetID: ac.a.ID, Component: in.Name, Mark: in.Mark, Year: optionalNumber(in.MarkYear), BagID: bag, CreatedBy: pgInt8(ac.user.UserID), Was: was})
}

// POST /v1/assets/:id/bags
func (s *Server) addBag(c *gin.Context) {
	ac, in, job, ok := s.readBag(c)
	if !ok {
		return
	}
	if len(in.PhotoKeys) > maxBagPhotos {
		badField(c, "photos", fmt.Sprintf("A bag can have at most %d photos.", maxBagPhotos))
		return
	}
	photos, ok := s.storePhotos(c, tmpBagPhotoPrefix(ac.a.ID), bagPhotoPrefix(ac.a.ID), in.PhotoKeys)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time: the number
			return err
		}
		n, err := q.CountBags(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n.Total >= maxBags {
			apiError(c, http.StatusBadRequest, "too_many", "A vehicle can have at most 2,000 bags.")
			return errHandled{}
		}
		if in.Number == 0 {
			in.Number = min(n.NextNumber, maxBagNumber)
		}
		if id, err = q.AddRemovedPart(ctx, store.AddRemovedPartParams{AssetID: ac.a.ID, Number: in.Number, Name: in.Name, Origin: in.Origin, Side: in.Side,
			FastenerCount: optionalNumber(in.FastenerCount), Fasteners: in.Fasteners, StoredAt: in.StoredAt, Verdict: in.Verdict, Kept: in.Kept, Note: in.Note,
			JobID: job, RemovedOn: in.removedOn, CreatedBy: pgInt8(ac.user.UserID)}); err != nil {
			return numberTaken(c, err, in.Number)
		}
		if err := in.mark(ctx, q, ac, id, ""); err != nil {
			return err
		}
		for _, p := range photos {
			if _, err := q.AddBagPhoto(ctx, store.AddBagPhotoParams{BagID: id, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height, CreatedBy: pgInt8(ac.user.UserID)}); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if err != nil {
		for _, p := range photos {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
	}
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"id": id, "number": in.Number})
	}
}

// loadBag is the bag :bag_id, locked, in a transaction on its vehicle.
func loadBag(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, id int64) (store.RemovedPart, error) {
	b, err := q.GetRemovedPart(ctx, store.GetRemovedPartParams{ID: id, AssetID: ac.a.ID})
	if isNotFound(err) {
		bagNotFound(c)
		return b, errHandled{}
	}
	return b, err
}

// PUT /v1/assets/:id/bags/:bag_id: as when added, without its photos.
func (s *Server) updateBag(c *gin.Context) {
	ac, in, job, ok := s.readBag(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		was, err := loadBag(ctx, c, q, ac, idParam(c, "bag_id"))
		if err != nil {
			return err
		}
		if in.Number == 0 {
			in.Number = was.Number
		}
		if err := q.SetRemovedPart(ctx, store.SetRemovedPartParams{ID: was.ID, Number: in.Number, Name: in.Name, Origin: in.Origin, Side: in.Side,
			FastenerCount: optionalNumber(in.FastenerCount), Fasteners: in.Fasteners, StoredAt: in.StoredAt, Verdict: in.Verdict, Kept: in.Kept, Note: in.Note,
			JobID: job, RemovedOn: in.removedOn}); err != nil {
			return numberTaken(c, err, in.Number)
		}
		if err := in.mark(ctx, q, ac, was.ID, was.Name); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// POST /v1/assets/:id/bags/state {"ids": [1, 2], "state": "refitted", "on": "2026-12-31", "why": ""}
// for one bag or several. off: it is off again.
func (s *Server) setBagState(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	var in struct {
		IDs   []int64 `json:"ids"`
		State string  `json:"state"`
		On    string  `json:"on"` // "": today
		Why   string  `json:"why"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.IDs) > maxBags {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	now := time.Now()
	if in.On == "" {
		in.On = now.UTC().Format(day)
	}
	on, fine := cleanDay(in.On, now)
	why, short := oneLine(in.Why, 300)
	switch {
	case len(in.IDs) == 0:
		badField(c, "ids", "Choose at least one bag.")
		return
	case bagStates[in.State] == "":
		badField(c, "state", "Choose whether it is back on, or stays off.")
		return
	case !fine:
		badField(c, "on", "Enter the day, not in the future.")
		return
	case !short:
		badField(c, "why", "Say why in at most 300 characters.")
		return
	case in.State == "left_off" && why == "":
		badField(c, "why", "Say why it stays off: later nobody remembers.")
		return
	}
	set := store.SetRemovedPartStateParams{State: in.State}
	if in.State != "off" {
		set.StateOn, set.StateBy, set.StateWhy = pgtype.Date{Time: on, Valid: true}, pgInt8(ac.user.UserID), why
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		for _, id := range in.IDs {
			b, err := loadBag(ctx, c, q, ac, id)
			if err != nil {
				return err
			}
			if in.State != "off" {
				shop, err := q.BagIsOutAt(ctx, id)
				if err == nil {
					badField(c, "ids", fmt.Sprintf("Bag %d, %s, is still out at %s. Say that it is back first.", b.Number, b.Name, shop))
					return errHandled{}
				}
				if !isNotFound(err) {
					return err
				}
			}
			set.ID = id
			if err := q.SetRemovedPartState(ctx, set); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// POST /v1/assets/:id/bags/move {"ids": [1, 2], "stored_at": "Shelf B2"}
func (s *Server) moveBags(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	var in struct {
		IDs      []int64 `json:"ids"`
		StoredAt string  `json:"stored_at"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.IDs) > maxBags {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	at, fine := oneLine(in.StoredAt, 120)
	switch {
	case len(in.IDs) == 0:
		badField(c, "ids", "Choose at least one bag.")
		return
	case !fine || at == "":
		badField(c, "stored_at", "Say where they are kept now, in at most 120 characters.")
		return
	}
	n, err := s.q.MoveRemovedParts(c.Request.Context(), store.MoveRemovedPartsParams{AssetID: ac.a.ID, Ids: in.IDs, StoredAt: at})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"moved": n})
}

// DELETE /v1/assets/:id/bags/:bag_id. What was said about how original the
// part is stays in that list; on a list of parts sent out it stays by name.
func (s *Server) deleteBag(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	ctx, id := c.Request.Context(), idParam(c, "bag_id")
	if id == 0 {
		bagNotFound(c)
		return
	}
	files, err := s.q.ListBagPhotoKeys(ctx, store.ListBagPhotoKeysParams{AssetID: ac.a.ID, One: id})
	if err != nil {
		internalError(c, err)
		return
	}
	n, err := s.q.DeleteRemovedPart(ctx, store.DeleteRemovedPartParams{ID: id, AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		bagNotFound(c)
		return
	}
	for _, f := range files {
		s.deleteQuietly(f.Key)
		s.deleteQuietly(f.ThumbKey)
	}
	c.Status(http.StatusNoContent)
}

// ---- photos of a bag ------------------------------------------------------------------------

func tmpBagPhotoPrefix(item int64) string { return fmt.Sprintf("tmp/bag-photo/%d/", item) }
func bagPhotoPrefix(item int64) string    { return fmt.Sprintf("bags/%d/", item) }

// POST /v1/assets/:id/bags/photos/upload {content_type, size} -> a presigned PUT
func (s *Server) presignBagPhoto(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	var in struct {
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if !logoTypes[in.ContentType] {
		apiError(c, http.StatusBadRequest, "invalid_type", "Choose a PNG, JPEG or WebP photo.")
		return
	}
	if in.Size <= 0 || in.Size > imaging.MaxPhotoBytes {
		apiError(c, http.StatusBadRequest, "too_large", "A photo can be at most 15 MB.")
		return
	}
	up, err := s.store.PresignPut(c.Request.Context(), tmpBagPhotoPrefix(ac.a.ID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// POST /v1/assets/:id/bags/:bag_id/photos {"key"}
func (s *Server) addBagPhoto(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	var in struct {
		Key string `json:"key"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	stored, ok := s.storePhotos(c, tmpBagPhotoPrefix(ac.a.ID), bagPhotoPrefix(ac.a.ID), []string{in.Key})
	if !ok {
		return
	}
	p, ctx := stored[0], c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		b, err := loadBag(ctx, c, q, ac, idParam(c, "bag_id"))
		if err != nil {
			return err
		}
		n, err := q.CountBagPhotos(ctx, b.ID)
		if err != nil {
			return err
		}
		if n >= maxBagPhotos {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("A bag can have at most %d photos.", maxBagPhotos))
			return errHandled{}
		}
		id, err = q.AddBagPhoto(ctx, store.AddBagPhotoParams{BagID: b.ID, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height, CreatedBy: pgInt8(ac.user.UserID)})
		return err
	})
	if err != nil {
		s.deleteQuietly(p.key)
		s.deleteQuietly(p.thumb)
	}
	if answered(c, err) {
		c.JSON(http.StatusCreated, s.toLogPhoto(logPhotoRow{ID: id, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height}))
	}
}

// DELETE /v1/assets/:id/bags/:bag_id/photos/:photo_id
func (s *Server) deleteBagPhoto(c *gin.Context) {
	ac, ok := s.loadVehicleWork(c, true)
	if !ok {
		return
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return
	}
	f, err := s.q.DeleteBagPhoto(c.Request.Context(), store.DeleteBagPhotoParams{ID: pid, BagID: idParam(c, "bag_id"), AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.deleteQuietly(f.Key)
	s.deleteQuietly(f.ThumbKey)
	c.Status(http.StatusNoContent)
}
