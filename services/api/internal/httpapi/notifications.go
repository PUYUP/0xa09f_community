package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
)

// notificationItem is one line in the list. Grouped notifications
// (BuddyPress total_count) carry every underlying id, so marking or deleting
// the line acts on all of them.
type notificationItem struct {
	IDs       []int64   `json:"ids"`
	Kind      string    `json:"kind"`
	Text      string    `json:"text"`
	URL       string    `json:"url"`
	ActorName string    `json:"actor_name"`
	Count     int       `json:"count"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

// group collapses rows of a groupable kind about the same item (and with
// the same read state) into one line, newest first.
func group(rows []store.ListNotificationsRow) []notificationItem {
	type acc struct {
		rows   []store.ListNotificationsRow
		actors map[int64]bool
	}
	order := []*acc{}
	index := map[string]*acc{}
	for _, r := range rows {
		k := notify.Get(r.Kind)
		if k == nil {
			continue // a kind that no longer exists: skip, like BuddyPress
		}
		key := fmt.Sprintf("%d", r.ID)
		if k.Groupable {
			key = fmt.Sprintf("%s|%d|%v", r.Kind, r.ItemID, r.ReadAt.Valid)
		}
		a, ok := index[key]
		if !ok {
			a = &acc{actors: map[int64]bool{}}
			index[key] = a
			order = append(order, a)
		}
		a.rows = append(a.rows, r)
		if r.ActorID.Valid {
			a.actors[r.ActorID.Int64] = true
		}
	}

	out := make([]notificationItem, 0, len(order))
	for _, a := range order {
		first := a.rows[0]
		data := map[string]string{}
		_ = json.Unmarshal(first.Data, &data)
		others := len(a.actors) - 1
		if others < 0 {
			others = 0
		}
		v := notify.View{
			Kind:        first.Kind,
			ActorName:   notify.DisplayName(first.ActorName, first.ActorHandle),
			OtherActors: others,
			Count:       len(a.rows),
			ItemID:      first.ItemID,
			SecondaryID: first.SecondaryItemID,
			Data:        data,
		}
		text, url := notify.Get(first.Kind).Render(v)
		ids := make([]int64, len(a.rows))
		for i, r := range a.rows {
			ids[i] = r.ID
		}
		out = append(out, notificationItem{
			IDs: ids, Kind: first.Kind, Text: text, URL: url, ActorName: v.ActorName,
			Count: len(a.rows), CreatedAt: first.CreatedAt, Read: first.ReadAt.Valid,
		})
	}
	return out
}

// notificationsPage: how many notifications one page shows (before grouping).
const notificationsPage = 100

// GET /v1/notifications?filter=unread|all&before=<id>: a page, newest first;
// next_before (when older ones remain) asks for the next page.
func (s *Server) listNotifications(c *gin.Context) {
	p, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	before, err := strconv.ParseInt(c.DefaultQuery("before", "0"), 10, 64)
	if err != nil || before < 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown page.")
		return
	}
	rows, err := s.q.ListNotifications(ctx, store.ListNotificationsParams{
		RecipientID: p.UserID, UnreadOnly: c.Query("filter") != "all", Before: before, MaxRows: notificationsPage + 1,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	var next int64
	if len(rows) > notificationsPage {
		rows = rows[:notificationsPage]
		next = rows[len(rows)-1].ID
	}
	count, err := s.q.CountUnreadNotifications(ctx, store.CountUnreadNotificationsParams{RecipientID: p.UserID, Groupable: notify.GroupableKinds()})
	if err != nil {
		internalError(c, err)
		return
	}
	resp := gin.H{"notifications": group(rows), "unread_count": count}
	if next > 0 {
		resp["next_before"] = next
	}
	c.JSON(http.StatusOK, resp)
}

// GET /v1/notifications/count: the bell (bp_notifications_get_unread_notification_count).
func (s *Server) countNotifications(c *gin.Context) {
	p, _ := authn.FromContext(c)
	count, err := s.q.CountUnreadNotifications(c.Request.Context(), store.CountUnreadNotificationsParams{RecipientID: p.UserID, Groupable: notify.GroupableKinds()})
	if err != nil {
		internalError(c, err)
		return
	}
	// The Messages icon's count comes along: both are shown on every page.
	messages, err := s.q.CountUnreadConversations(c.Request.Context(), p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"unread_count": count, "unread_messages": messages})
}

// POST /v1/notifications/bulk {"action": "read"|"unread"|"delete", "ids": [..]}
// (bp_notifications_bulk_manage_notifications). Always limited to the
// caller's own notifications.
func (s *Server) bulkNotifications(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in struct {
		Action string  `json:"action"`
		IDs    []int64 `json:"ids"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.IDs) == 0 || len(in.IDs) > 500 {
		apiError(c, http.StatusBadRequest, "invalid", "Choose at least one notification.")
		return
	}
	ctx := c.Request.Context()
	var (
		n   int64
		err error
	)
	switch in.Action {
	case "read":
		n, err = s.q.MarkNotificationsRead(ctx, store.MarkNotificationsReadParams{RecipientID: p.UserID, Ids: in.IDs})
	case "unread":
		n, err = s.q.MarkNotificationsUnread(ctx, store.MarkNotificationsUnreadParams{RecipientID: p.UserID, Ids: in.IDs})
	case "delete":
		n, err = s.q.DeleteNotifications(ctx, store.DeleteNotificationsParams{RecipientID: p.UserID, Ids: in.IDs})
	default:
		apiError(c, http.StatusBadRequest, "invalid_action", "Action must be read, unread or delete.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changed": n})
}

// POST /v1/notifications/read-all
func (s *Server) readAllNotifications(c *gin.Context) {
	p, _ := authn.FromContext(c)
	n, err := s.q.MarkAllNotificationsRead(c.Request.Context(), p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changed": n})
}

type notificationSetting struct {
	Kind           string `json:"kind"`
	Label          string `json:"label"`
	Description    string `json:"description"`
	EmailAvailable bool   `json:"email_available"`
	EmailEnabled   bool   `json:"email_enabled"`
	EmailLocked    bool   `json:"email_locked"`
}

// GET /v1/notification-settings
func (s *Server) listNotificationSettings(c *gin.Context) {
	p, _ := authn.FromContext(c)
	prefs, err := s.q.ListNotificationPreferences(c.Request.Context(), p.UserID)
	if err != nil {
		internalError(c, err)
		return
	}
	chosen := map[string]bool{}
	for _, pr := range prefs {
		if pr.Channel == "email" {
			chosen[pr.Kind] = pr.Enabled
		}
	}
	out := []notificationSetting{}
	for _, k := range notify.All() {
		enabled := k.EmailDefault
		if v, ok := chosen[k.Key]; ok && !k.EmailLocked {
			enabled = v
		}
		out = append(out, notificationSetting{
			Kind: k.Key, Label: k.Label, Description: k.Description,
			EmailAvailable: k.HasEmail(), EmailEnabled: k.HasEmail() && enabled, EmailLocked: k.EmailLocked,
		})
	}
	c.JSON(http.StatusOK, gin.H{"settings": out})
}

// PUT /v1/notification-settings {"email": {"kind": true|false, ...}}
func (s *Server) updateNotificationSettings(c *gin.Context) {
	p, _ := authn.FromContext(c)
	var in struct {
		Email map[string]bool `json:"email"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	ctx := c.Request.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		internalError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	for key, enabled := range in.Email {
		k := notify.Get(key)
		if k == nil || !k.HasEmail() {
			apiError(c, http.StatusBadRequest, "invalid_kind", "Unknown notification type: "+key)
			return
		}
		if k.EmailLocked {
			continue // e.g. invitation emails: always sent
		}
		if err := q.SetNotificationPreference(ctx, store.SetNotificationPreferenceParams{
			UserID: p.UserID, Kind: key, Channel: "email", Enabled: enabled,
		}); err != nil {
			internalError(c, err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		internalError(c, err)
		return
	}
	s.listNotificationSettings(c)
}
