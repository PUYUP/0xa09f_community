package httpapi

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/paths"
	"a09f/api/internal/store"
)

// Following an item (a repair, project or tool), a workshop, a model or a
// person. What is new there comes as one line per follow under the bell and
// at most one email a day (package news), and on the Following feed. How many
// follow something is shown to everyone; who does, only to whom it is about.

const (
	maxFollows      = 1000
	followsPageSize = 50
)

// followOf is the one thing followed (the others 0 or "").
type followOf struct {
	item, workshop, person int64
	brandKey, modelKey     string
	field                  string // a model's
}

// followState goes with what can be followed.
type followState struct {
	Followers int32 `json:"followers"`
	// The viewer's follow; absent: they do not follow it.
	ID     int64 `json:"id,omitempty"`
	Notify bool  `json:"notify,omitempty"`
}

// followed is how many follow something and whether the viewer does. Looking
// at it is also having seen what was new there.
func (s *Server) followed(ctx context.Context, viewer int64, of followOf) (*followState, error) {
	st, err := s.q.FollowState(ctx, store.FollowStateParams{Viewer: viewer, AssetID: of.item, WorkshopID: of.workshop, PersonID: of.person, BrandKey: of.brandKey, ModelKey: of.modelKey, Field: of.field})
	if err != nil {
		return nil, err
	}
	if st.ID != 0 && viewer != 0 {
		if _, err := s.q.MarkNotificationsReadByItem(ctx, store.MarkNotificationsReadByItemParams{RecipientID: viewer, ItemID: st.ID, Kinds: []string{notify.FollowNews}}); err != nil {
			return nil, err
		}
	}
	return &followState{Followers: st.Followers, ID: st.ID, Notify: st.Notify}, nil
}

// follow adds one, and tells `tell` (who it is about; 0: nobody) the first time.
func (s *Server) follow(c *gin.Context, of followOf, told notify.Input) {
	me, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	n, err := s.q.CountFollows(ctx, me.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	if n >= maxFollows {
		apiError(c, http.StatusConflict, "too_many", "You follow "+strconv.Itoa(maxFollows)+" things already. Stop following something first.")
		return
	}
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		_, err := q.AddFollow(ctx, store.AddFollowParams{UserID: me.UserID, AssetID: of.item, WorkshopID: of.workshop, PersonID: of.person, BrandKey: of.brandKey, ModelKey: of.modelKey, Field: of.field})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // followed already
		}
		if err != nil || told.Recipient == 0 {
			return err
		}
		blocked, err := q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: told.Recipient, BlockedID: me.UserID})
		if err != nil || blocked {
			return err
		}
		told.Actor = me.UserID
		return s.notify.Once(ctx, tx, told)
	})
	if err != nil {
		internalError(c, err)
		return
	}
	st, err := s.followed(ctx, me.UserID, of)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}

// POST /v1/assets/:id/follow
func (s *Server) followItem(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	if !canFollowItem(ac) {
		apiError(c, http.StatusBadRequest, "invalid", "This cannot be followed.")
		return
	}
	s.follow(c, followOf{item: ac.a.ID}, notify.Input{Recipient: ac.a.CreatedBy.Int64, Kind: notify.FollowsItem, ItemID: ac.a.ID,
		Data: workshopData(*ac.w, "item_name", ac.a.Name, "item_section", itemSection(ac.a.Kind), "item_id", itoa64(ac.a.ID))})
}

// canFollowItem: parts are the workshop's own, and nothing happens with an
// item whose workshop is gone.
func canFollowItem(ac assetCtx) bool { return ac.w != nil && hasLogbook(ac.a.Kind) }

// POST /v1/workshops/:slug/follow
func (s *Server) followWorkshop(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	owner, err := s.q.GetWorkshopOwner(c.Request.Context(), wc.w.ID)
	if err != nil && !isNotFound(err) {
		internalError(c, err)
		return
	}
	s.follow(c, followOf{workshop: wc.w.ID}, notify.Input{Recipient: owner, Kind: notify.FollowsWorkshop, ItemID: wc.w.ID, Data: workshopData(wc.w)})
}

// POST /v1/profiles/:handle/follow
func (s *Server) followPerson(c *gin.Context) {
	me, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	prof, err := s.q.GetProfileByHandle(ctx, strings.ToLower(strings.TrimPrefix(c.Param("handle"), "@")))
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "There is no one with that handle.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if prof.UserID == me.UserID {
		apiError(c, http.StatusBadRequest, "invalid", "That is you.")
		return
	}
	mine, err := s.q.GetProfile(ctx, me.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	s.follow(c, followOf{person: prof.UserID}, notify.Input{Recipient: prof.UserID, Kind: notify.FollowsYou, Data: map[string]string{"handle": mine.Handle}})
}

// POST /v1/models/:brand/:model/follow?field=
func (s *Server) followModel(c *gin.Context) {
	me, _ := authn.FromContext(c)
	bk, mk, field, ok := modelParams(c)
	if !ok {
		return
	}
	sum, err := s.q.ModelSummary(c.Request.Context(), store.ModelSummaryParams{BrandKey: pgText(bk), ModelKey: pgText(mk), Field: field, Viewer: me.UserID})
	if err != nil {
		internalError(c, err)
		return
	}
	if sum.Items == 0 {
		apiError(c, http.StatusNotFound, "not_found", "No repairs of that model yet.")
		return
	}
	s.follow(c, followOf{brandKey: bk, modelKey: mk, field: field}, notify.Input{})
}

// ---- what one follows -------------------------------------------------------------------

type followItem struct {
	ID        int64     `json:"id"`
	Of        string    `json:"of"` // item, workshop, model, person
	Field     string    `json:"field,omitempty"`
	Notify    bool      `json:"notify"`
	CreatedAt time.Time `json:"created_at"`
	// Nothing below when it may not be looked at any more.
	Seen        bool    `json:"seen"`
	Name        string  `json:"name,omitempty"`
	About       string  `json:"about,omitempty"` // an item's workshop, a person's handle
	Items       int32   `json:"items,omitempty"` // a model's
	URL         string  `json:"url,omitempty"`
	ImageURL    *string `json:"image_url,omitempty"`
	Kind        string  `json:"kind,omitempty"` // an item's kind, status and outcome
	VehicleType string  `json:"vehicle_type,omitempty"`
	Status      string  `json:"status,omitempty"`
	Outcome     string  `json:"outcome,omitempty"`
}

// GET /v1/follows?of=item|workshop|model|person&before=<id>
func (s *Server) listFollows(c *gin.Context) {
	me, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	of := c.Query("of")
	before, err := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
	if err != nil || before < 0 || !contains([]string{"", "item", "workshop", "model", "person"}, of) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown filter.")
		return
	}
	rows, err := s.q.ListFollows(ctx, store.ListFollowsParams{UserID: me.UserID, Of: of, Before: before, MaxRows: followsPageSize + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > followsPageSize
	if more {
		rows = rows[:followsPageSize]
	}
	out := make([]followItem, 0, len(rows))
	for _, r := range rows {
		f := followItem{ID: r.ID, Of: r.Of, Field: r.Field, Notify: r.Notify, CreatedAt: r.CreatedAt, Seen: r.Seen}
		if r.Seen {
			image := ""
			switch r.Of {
			case "item":
				f.Name, f.About, f.URL, image = r.AssetName, r.WorkshopName, paths.Item(r.WorkshopSlug, r.AssetKind, r.AssetID), r.CoverThumbKey
				f.Kind, f.VehicleType, f.Status, f.Outcome = r.AssetKind, r.VehicleType, r.AssetStatus, r.AssetOutcome
			case "workshop":
				f.Name, f.URL, image = r.WorkshopName, "/w/"+r.WorkshopSlug, r.WorkshopLogoKey
			case "person":
				f.Name, f.About, f.URL = notify.DisplayName(r.DisplayName, r.Handle), "@"+r.Handle, "/u/"+r.Handle
				if r.AvatarKey != "" {
					_, small := s.avatarURLs(r.AvatarKey)
					f.ImageURL = &small
				}
			case "model":
				f.Name = cmp.Or(strings.TrimSpace(r.Brand+" "+r.Model), r.BrandKey+" "+r.ModelKey)
				f.Items, f.URL = r.Items, paths.Model(r.Field, r.BrandKey, r.ModelKey)
			}
			if image != "" {
				u := s.store.URL(image)
				f.ImageURL = &u
			}
		}
		out = append(out, f)
	}
	n, err := s.q.CountFollowsByKind(ctx, me.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"follows": out, "has_more": more, "counts": gin.H{"item": n.Items, "workshop": n.Workshops, "model": n.Models, "person": n.People}})
}

func followID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("fid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "You do not follow that.")
		return 0, false
	}
	return id, true
}

// PATCH /v1/follows/:fid {"notify": false}: still on the Following feed, but
// nothing under the bell or by email.
func (s *Server) updateFollow(c *gin.Context) {
	me, _ := authn.FromContext(c)
	id, ok := followID(c)
	if !ok {
		return
	}
	var in struct {
		Notify *bool `json:"notify"`
	}
	if c.ShouldBindJSON(&in) != nil || in.Notify == nil {
		apiError(c, http.StatusBadRequest, "invalid", "Say whether to be told what is new.")
		return
	}
	err := s.inTx(c.Request.Context(), func(_ pgx.Tx, q *store.Queries) error {
		n, err := q.SetFollowNotify(c.Request.Context(), store.SetFollowNotifyParams{ID: id, UserID: me.UserID, Notify: *in.Notify})
		if err != nil {
			return err
		}
		if n == 0 {
			return pgx.ErrNoRows
		}
		if !*in.Notify {
			return q.DeleteNews(c.Request.Context(), store.DeleteNewsParams{RecipientID: me.UserID, FollowID: id})
		}
		return nil
	})
	s.followChanged(c, err)
}

// DELETE /v1/follows/:fid
func (s *Server) unfollow(c *gin.Context) {
	me, _ := authn.FromContext(c)
	id, ok := followID(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		of, err := q.DeleteFollow(ctx, store.DeleteFollowParams{ID: id, UserID: me.UserID})
		if err != nil {
			return err
		}
		if err := q.DeleteNews(ctx, store.DeleteNewsParams{RecipientID: me.UserID, FollowID: id}); err != nil {
			return err
		}
		// Who was told, and did not see it yet, need not any more.
		switch {
		case of.AssetID != 0:
			return s.notify.Unlike(ctx, tx, notify.FollowsItem, of.AssetID, me.UserID)
		case of.WorkshopID != 0:
			return s.notify.Unlike(ctx, tx, notify.FollowsWorkshop, of.WorkshopID, me.UserID)
		case of.PersonID != 0:
			return q.DeleteUnreadNotificationOf(ctx, store.DeleteUnreadNotificationOfParams{RecipientID: of.PersonID, Kind: notify.FollowsYou, SecondaryItemID: me.UserID})
		}
		return nil
	})
	s.followChanged(c, err)
}

func (s *Server) followChanged(c *gin.Context, err error) {
	switch {
	case isNotFound(err):
		apiError(c, http.StatusNotFound, "not_found", "You do not follow that.")
	case err != nil:
		internalError(c, err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
