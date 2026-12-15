package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/authn"
	"a09f/api/internal/notify"
	"a09f/api/internal/store"
)

// Private messages between two people: one conversation per pair. A person
// can block someone, whose messages are then refused (they are not told).
// The recipient gets an email (kind message.new, at most one per
// conversation every 15 minutes); the Messages icon shows what is unread.

const (
	maxMessageBody = 4000
	// New conversations a person may start in a day: enough for real use,
	// too few for spam.
	maxNewConversationsPerDay = 20
	conversationsPage         = 30
	messagesPage              = 50
	previewLength             = 140
)

type personRef struct {
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
}

// otherPerson is nil when their account is gone.
func otherPerson(id pgtype.Int8, handle, name pgtype.Text) *personRef {
	if !id.Valid {
		return nil
	}
	return &personRef{Handle: handle.String, DisplayName: name.String}
}

type messageService struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	WorkshopSlug string `json:"workshop_slug"`
	WorkshopName string `json:"workshop_name"`
}

type messageResponse struct {
	ID        int64     `json:"id"`
	Mine      bool      `json:"mine"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	// The service it asks about (null: none, or the service was removed).
	Service *messageService `json:"service"`
}

func cleanMessageBody(raw string) (string, string) {
	body := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	switch {
	case body == "":
		return "", "Please write a message."
	case len([]rune(body)) > maxMessageBody:
		return "", fmt.Sprintf("A message can be at most %d characters.", maxMessageBody)
	}
	return body, ""
}

func pair(a, b int64) (low, high int64) {
	if a < b {
		return a, b
	}
	return b, a
}

func conversationParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("cid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Conversation not found.")
		return 0, false
	}
	return id, true
}

// loadConversation: a conversation the caller is in (404 otherwise).
func (s *Server) loadConversation(c *gin.Context) (store.GetMyConversationRow, authn.Principal, bool) {
	me, _ := authn.FromContext(c)
	id, ok := conversationParam(c)
	if !ok {
		return store.GetMyConversationRow{}, me, false
	}
	conv, err := s.q.GetMyConversation(c.Request.Context(), store.GetMyConversationParams{ID: id, UserID: me.UserID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Conversation not found.")
		return conv, me, false
	}
	if err != nil {
		internalError(c, err)
		return conv, me, false
	}
	return conv, me, true
}

// mayMessage reports why `from` may not write to `to` ("" when they may).
func mayMessage(ctx context.Context, q *store.Queries, from, to int64) (string, error) {
	iBlocked, err := q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: from, BlockedID: to})
	if err != nil || iBlocked {
		return "You blocked this person. Unblock them to send a message.", err
	}
	theyBlocked, err := q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: to, BlockedID: from})
	if err != nil || theyBlocked {
		return "You cannot send messages to this person.", err
	}
	return "", nil
}

// send adds the message (and the conversation, the first time) and queues
// the recipient's email. Runs in tx.
func (s *Server) send(ctx context.Context, tx pgx.Tx, q *store.Queries, from, to int64, convID int64, body string, serviceID pgtype.Int8) (store.Message, error) {
	msg, err := q.InsertMessage(ctx, store.InsertMessageParams{
		ConversationID: convID, SenderID: from, Body: body, ServiceID: serviceID,
	})
	if err != nil {
		return msg, err
	}
	if err := q.TouchConversation(ctx, convID); err != nil {
		return msg, err
	}
	// What the sender writes, they have read.
	if err := q.MarkConversationRead(ctx, store.MarkConversationReadParams{
		ConversationID: convID, UserID: from, LastReadID: msg.ID,
	}); err != nil {
		return msg, err
	}
	sender, err := q.GetProfile(ctx, from)
	if err != nil {
		return msg, err
	}
	cid := strconv.FormatInt(convID, 10)
	err = s.notify.Email(ctx, tx, notify.Input{
		Recipient: to, Kind: notify.MessageNew, Actor: from, ItemID: convID,
		Data: map[string]string{
			"conversation_id": cid, "thread_key": "m:" + cid, "noun": "message",
			"item_name": notify.DisplayName(sender.DisplayName, sender.Handle),
		},
	})
	return msg, err
}

// ---- handlers ----------------------------------------------------------------

type conversationSummary struct {
	ID            int64      `json:"id"`
	Other         *personRef `json:"other"`
	LastMessage   string     `json:"last_message"` // shortened
	LastMine      bool       `json:"last_mine"`
	LastMessageAt time.Time  `json:"last_message_at"`
	Unread        bool       `json:"unread"`
}

// GET /v1/conversations?before=<id>: the caller's conversations, newest first.
func (s *Server) listConversations(c *gin.Context) {
	me, _ := authn.FromContext(c)
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListMyConversations(c.Request.Context(), store.ListMyConversationsParams{
		UserID: me.UserID, Before: before, MaxRows: conversationsPage + 1,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > conversationsPage
	if more {
		rows = rows[:conversationsPage]
	}
	out := make([]conversationSummary, 0, len(rows))
	for _, r := range rows {
		preview := strings.Join(strings.Fields(r.LastBody), " ")
		if runes := []rune(preview); len(runes) > previewLength {
			preview = string(runes[:previewLength-1]) + "…"
		}
		out = append(out, conversationSummary{
			ID: r.ID, Other: otherPerson(r.OtherID, r.OtherHandle, r.OtherName),
			LastMessage: preview, LastMine: r.LastSenderID == me.UserID,
			LastMessageAt: r.LastMessageAt, Unread: r.Unread,
		})
	}
	c.JSON(http.StatusOK, gin.H{"conversations": out, "has_more": more})
}

// GET /v1/conversations/:cid?before=<message id>: its messages, newest first.
// Reading the newest page marks the conversation read.
func (s *Server) getConversation(c *gin.Context) {
	conv, me, ok := s.loadConversation(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListMessages(ctx, store.ListMessagesParams{ConversationID: conv.ID, Before: before, MaxRows: messagesPage + 1})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > messagesPage
	if more {
		rows = rows[:messagesPage]
	}
	out := make([]messageResponse, 0, len(rows))
	for _, r := range rows {
		m := messageResponse{ID: r.ID, Mine: r.SenderID == me.UserID, Body: r.Body, CreatedAt: r.CreatedAt}
		if r.ServiceID.Valid {
			m.Service = &messageService{
				ID: r.ServiceID.Int64, Name: r.ServiceName.String, Category: r.ServiceCategory.String,
				WorkshopSlug: r.ServiceWorkshopSlug.String, WorkshopName: r.ServiceWorkshopName.String,
			}
		}
		out = append(out, m)
	}
	if before == 0 && len(rows) > 0 && rows[0].ID > conv.LastReadID {
		if err := s.q.MarkConversationRead(ctx, store.MarkConversationReadParams{
			ConversationID: conv.ID, UserID: me.UserID, LastReadID: rows[0].ID,
		}); err != nil {
			internalError(c, err)
			return
		}
	}
	blocked := false
	if conv.OtherID.Valid {
		if blocked, err = s.q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: me.UserID, BlockedID: conv.OtherID.Int64}); err != nil {
			internalError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"id": conv.ID, "other": otherPerson(conv.OtherID, conv.OtherHandle, conv.OtherName),
		"blocked": blocked, "messages": out, "has_more": more,
	})
}

// POST /v1/conversations {to, service_id, body}: write to someone (by
// handle), or about a workshop's service (to its owner). Continues the
// conversation the two already have.
func (s *Server) startConversation(c *gin.Context) {
	me, _ := authn.FromContext(c)
	var in struct {
		To        string `json:"to"`
		ServiceID int64  `json:"service_id"`
		Body      string `json:"body"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanMessageBody(in.Body)
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "body", "message": msg})
		return
	}
	ctx := c.Request.Context()
	var to int64
	var serviceID pgtype.Int8
	switch {
	case in.ServiceID != 0:
		svc, _, ok := s.loadServiceID(c, in.ServiceID)
		if !ok {
			return
		}
		owner, err := s.q.GetWorkshopOwner(ctx, svc.WorkshopID)
		if err != nil {
			internalError(c, err)
			return
		}
		to, serviceID = owner, pgtype.Int8{Int64: svc.ID, Valid: true}
	case strings.TrimSpace(in.To) != "":
		p, err := s.q.GetProfileByHandle(ctx, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(in.To), "@")))
		if isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "Nobody has that handle.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		to = p.UserID
	default:
		apiError(c, http.StatusBadRequest, "invalid", "Choose who the message is for.")
		return
	}
	if to == me.UserID {
		apiError(c, http.StatusBadRequest, "self", "You cannot send a message to yourself.")
		return
	}
	if why, err := mayMessage(ctx, s.q, me.UserID, to); err != nil || why != "" {
		if err != nil {
			internalError(c, err)
			return
		}
		apiError(c, http.StatusForbidden, "cannot_message", why)
		return
	}

	low, high := pair(me.UserID, to)
	var convID int64
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		conv, err := q.FindConversation(ctx, store.FindConversationParams{UserLow: low, UserHigh: high})
		if isNotFound(err) {
			n, err := q.CountConversationsStartedSince(ctx, store.CountConversationsStartedSinceParams{
				StartedBy: me.UserID, Since: time.Now().Add(-24 * time.Hour),
			})
			if err != nil {
				return err
			}
			if n >= maxNewConversationsPerDay {
				return errTooManyConversations
			}
			if conv, err = q.CreateConversation(ctx, store.CreateConversationParams{UserLow: low, UserHigh: high, StartedBy: me.UserID}); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		// Both sides (a no-op once they are there).
		for _, u := range []int64{me.UserID, to} {
			if err := q.AddConversationMember(ctx, store.AddConversationMemberParams{ConversationID: conv.ID, UserID: u}); err != nil {
				return err
			}
		}
		convID = conv.ID
		_, err = s.send(ctx, tx, q, me.UserID, to, conv.ID, body, serviceID)
		return err
	})
	if err == errTooManyConversations {
		apiError(c, http.StatusTooManyRequests, "too_many",
			fmt.Sprintf("You can start at most %d new conversations a day. Please try again tomorrow.", maxNewConversationsPerDay))
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": convID})
}

var errTooManyConversations = fmt.Errorf("too many new conversations")

// POST /v1/conversations/:cid/messages {body}: reply.
func (s *Server) replyInConversation(c *gin.Context) {
	conv, me, ok := s.loadConversation(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	body, msg := cleanMessageBody(in.Body)
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "body", "message": msg})
		return
	}
	if !conv.OtherID.Valid {
		apiError(c, http.StatusGone, "gone", "This person's account no longer exists.")
		return
	}
	ctx := c.Request.Context()
	to := conv.OtherID.Int64
	if why, err := mayMessage(ctx, s.q, me.UserID, to); err != nil || why != "" {
		if err != nil {
			internalError(c, err)
			return
		}
		apiError(c, http.StatusForbidden, "cannot_message", why)
		return
	}
	var sent store.Message
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		// Their side, should it be missing (a no-op once it is there).
		if err := q.AddConversationMember(ctx, store.AddConversationMemberParams{ConversationID: conv.ID, UserID: to}); err != nil {
			return err
		}
		var err error
		sent, err = s.send(ctx, tx, q, me.UserID, to, conv.ID, body, pgtype.Int8{})
		return err
	})
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusCreated, messageResponse{ID: sent.ID, Mine: true, Body: sent.Body, CreatedAt: sent.CreatedAt})
}

// PUT /v1/conversations/:cid/block, DELETE to unblock: the other person's
// messages are refused (they are not told).
func (s *Server) blockInConversation(c *gin.Context) {
	conv, me, ok := s.loadConversation(c)
	if !ok {
		return
	}
	if !conv.OtherID.Valid {
		apiError(c, http.StatusGone, "gone", "This person's account no longer exists.")
		return
	}
	ctx := c.Request.Context()
	var err error
	if c.Request.Method == http.MethodDelete {
		err = s.q.UnblockPerson(ctx, store.UnblockPersonParams{BlockerID: me.UserID, BlockedID: conv.OtherID.Int64})
	} else {
		err = s.q.BlockPerson(ctx, store.BlockPersonParams{BlockerID: me.UserID, BlockedID: conv.OtherID.Int64})
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
