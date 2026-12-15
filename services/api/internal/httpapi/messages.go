package httpapi

import (
	"context"
	"errors"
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
	"a09f/api/internal/workshop"
)

// Private messages. Two kinds of conversation:
//
//   - person:   two people, one conversation per pair (a profile's Message
//     button). Either can block the other.
//   - workshop: someone asking about a workshop's service, and the workshop's
//     owner and admins (whoever they are now), one per asker and workshop.
//     The asker can block the workshop; its owner and admins can block the
//     asker from asking again.
//
// Blocked people are not told; their messages are refused. The other side
// gets an email (kind message.new, at most one per conversation every 15
// minutes); the Messages icon shows what is unread. Anyone may hide a
// conversation from their list (it comes back with a newer message) and
// report a message to the a09f team.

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
	Handle      string  `json:"handle"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url,omitempty"` // their profile photo (small)
}

// otherPerson is nil when there is none (or their account is gone).
func otherPerson(id pgtype.Int8, handle, name pgtype.Text) *personRef {
	if !id.Valid {
		return nil
	}
	return &personRef{Handle: handle.String, DisplayName: name.String}
}

type workshopRef struct {
	Slug    string  `json:"slug"`
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"`
}

func (s *Server) workshopRef(slug, name, logo pgtype.Text) *workshopRef {
	if !slug.Valid {
		return nil
	}
	w := &workshopRef{Slug: slug.String, Name: name.String}
	if logo.Valid && logo.String != "" {
		u := s.store.URL(logo.String)
		w.LogoURL = &u
	}
	return w
}

type messageService struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	WorkshopSlug string `json:"workshop_slug"`
	WorkshopName string `json:"workshop_name"`
}

type messageResponse struct {
	ID        int64      `json:"id"`
	Mine      bool       `json:"mine"`
	Sender    *personRef `json:"sender"` // null: their account is gone
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	// The service it asks about (null: none, or the service was removed).
	Service *messageService `json:"service"`
}

func cleanMessageBody(raw string) (string, string) {
	body := strings.TrimSpace(plainSpaces(strings.ReplaceAll(raw, "\r\n", "\n")))
	switch {
	case body == "":
		return "", "Please write a message."
	case len([]rune(body)) > maxMessageBody:
		return "", fmt.Sprintf("A message can be at most %d characters.", maxMessageBody)
	}
	return body, ""
}

func bindMessageBody(c *gin.Context, in any, raw *string) (string, bool) {
	if err := c.ShouldBindJSON(in); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return "", false
	}
	body, msg := cleanMessageBody(*raw)
	if msg != "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid", "field": "body", "message": msg})
		return "", false
	}
	return body, true
}

func pair(a, b int64) (low, high int64) {
	if a < b {
		return a, b
	}
	return b, a
}

// convCtx is a conversation the caller may read.
type convCtx struct {
	store.GetConversationRow
	me authn.Principal
}

func (cc convCtx) isWorkshop() bool { return cc.Kind == "workshop" }

// asStaff: the caller answers for the workshop (not the asker).
func (cc convCtx) asStaff() bool { return cc.isWorkshop() && cc.AskerID.Int64 != cc.me.UserID }

func (s *Server) loadConversation(c *gin.Context) (convCtx, bool) {
	me, _ := authn.FromContext(c)
	id, err := strconv.ParseInt(c.Param("cid"), 10, 64)
	if err != nil || id <= 0 {
		apiError(c, http.StatusNotFound, "not_found", "Conversation not found.")
		return convCtx{}, false
	}
	row, err := s.q.GetConversation(c.Request.Context(), store.GetConversationParams{ID: id, Viewer: me.UserID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Conversation not found.")
		return convCtx{}, false
	}
	if err != nil {
		internalError(c, err)
		return convCtx{}, false
	}
	return convCtx{GetConversationRow: row, me: me}, true
}

// blockedByMe: the caller blocked the other side of this conversation.
func (s *Server) blockedByMe(ctx context.Context, cc convCtx) (bool, error) {
	switch {
	case !cc.isWorkshop():
		if !cc.OtherID.Valid {
			return false, nil
		}
		return s.q.IsBlocked(ctx, store.IsBlockedParams{BlockerID: cc.me.UserID, BlockedID: cc.OtherID.Int64})
	case !cc.WorkshopID.Valid:
		return false, nil
	case cc.asStaff():
		return s.q.IsWorkshopBlocked(ctx, store.IsWorkshopBlockedParams{WorkshopID: cc.WorkshopID.Int64, UserID: cc.AskerID.Int64, ByWorkshop: true})
	default:
		return s.q.IsWorkshopBlocked(ctx, store.IsWorkshopBlockedParams{WorkshopID: cc.WorkshopID.Int64, UserID: cc.me.UserID, ByWorkshop: false})
	}
}

// cannotReply says why the caller may not write in this conversation ("" when
// they may).
func (s *Server) cannotReply(ctx context.Context, q *store.Queries, cc convCtx) (string, error) {
	if !cc.isWorkshop() {
		if !cc.OtherID.Valid {
			return "This person's account no longer exists.", nil
		}
		return mayMessage(ctx, q, cc.me.UserID, cc.OtherID.Int64)
	}
	if !cc.WorkshopID.Valid {
		return "This workshop no longer exists.", nil
	}
	wid, asker := cc.WorkshopID.Int64, cc.AskerID.Int64
	byWorkshop, err := q.IsWorkshopBlocked(ctx, store.IsWorkshopBlockedParams{WorkshopID: wid, UserID: asker, ByWorkshop: true})
	if err != nil {
		return "", err
	}
	byAsker, err := q.IsWorkshopBlocked(ctx, store.IsWorkshopBlockedParams{WorkshopID: wid, UserID: asker, ByWorkshop: false})
	if err != nil {
		return "", err
	}
	switch {
	case cc.asStaff() && byWorkshop:
		return "The workshop blocked this person. Unblock them to write again.", nil
	case cc.asStaff() && byAsker:
		return "This person no longer takes messages from this workshop.", nil
	case !cc.asStaff() && byAsker:
		return "You blocked this workshop. Unblock it to write again.", nil
	case !cc.asStaff() && byWorkshop:
		return "This workshop does not take messages from you.", nil
	}
	return "", nil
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

// send adds the message and queues the emails of the other side. Runs in tx.
// workshopName is set for workshop conversations.
func (s *Server) send(ctx context.Context, tx pgx.Tx, q *store.Queries, conv store.Conversation, from int64, body string, serviceID pgtype.Int8, workshopName string) (store.Message, error) {
	msg, err := q.InsertMessage(ctx, store.InsertMessageParams{
		ConversationID: conv.ID, SenderID: from, Body: body, ServiceID: serviceID,
	})
	if err != nil {
		return msg, err
	}
	if err := q.TouchConversation(ctx, conv.ID); err != nil {
		return msg, err
	}
	// What the sender writes, they have read.
	if err := q.MarkConversationRead(ctx, store.MarkConversationReadParams{
		ConversationID: conv.ID, UserID: from, LastReadID: msg.ID,
	}); err != nil {
		return msg, err
	}
	sender, err := q.GetProfile(ctx, from)
	if err != nil {
		return msg, err
	}
	senderName := notify.DisplayName(sender.DisplayName, sender.Handle)
	cid := strconv.FormatInt(conv.ID, 10)
	data := func(extra ...string) map[string]string {
		d := map[string]string{"conversation_id": cid, "thread_key": "m:" + cid, "noun": "message", "item_name": senderName}
		for i := 0; i+1 < len(extra); i += 2 {
			d[extra[i]] = extra[i+1]
		}
		return d
	}
	var recipients []int64
	var d map[string]string
	switch {
	case conv.Kind != "workshop":
		recipients = []int64{conv.UserLow.Int64 + conv.UserHigh.Int64 - from}
		d = data()
	case from == conv.AskerID.Int64:
		// To everyone who answers for the workshop.
		if recipients, err = q.WorkshopStaff(ctx, conv.WorkshopID.Int64); err != nil {
			return msg, err
		}
		d = data("workshop_name", workshopName, "to_workshop", "1")
	default:
		recipients = []int64{conv.AskerID.Int64}
		d = data("workshop_name", workshopName, "item_name", workshopName)
	}
	for _, to := range recipients {
		if err := s.notify.Email(ctx, tx, notify.Input{
			Recipient: to, Kind: notify.MessageNew, Actor: from, ItemID: conv.ID, Data: d,
		}); err != nil {
			return msg, err
		}
	}
	return msg, nil
}

// ---- handlers ----------------------------------------------------------------

type conversationSummary struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	// The other person, or (the asker's view of a workshop conversation) nil.
	Other *personRef `json:"other"`
	// The workshop of a workshop conversation (nil once it is deleted).
	Workshop      *workshopRef `json:"workshop"`
	AsStaff       bool         `json:"as_staff"` // the caller answers for the workshop
	LastMessage   string       `json:"last_message"`
	LastMine      bool         `json:"last_mine"`
	LastMessageAt time.Time    `json:"last_message_at"`
	Unread        bool         `json:"unread"`
}

// GET /v1/conversations?before=<id>: the caller's conversations, newest first.
func (s *Server) listConversations(c *gin.Context) {
	me, _ := authn.FromContext(c)
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListMyConversations(c.Request.Context(), store.ListMyConversationsParams{
		Viewer: me.UserID, Before: before, MaxRows: conversationsPage + 1,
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
			ID: r.ID, Kind: r.Kind, Other: otherPerson(r.OtherID, r.OtherHandle, r.OtherName),
			Workshop:    s.workshopRef(r.WorkshopSlug, r.WorkshopName, r.WorkshopLogoKey),
			AsStaff:     r.Kind == "workshop" && r.AskerID.Int64 != me.UserID,
			LastMessage: preview, LastMine: r.LastSenderID == me.UserID,
			LastMessageAt: r.LastMessageAt, Unread: r.Unread,
		})
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"conversations": out, "has_more": more})
}

// GET /v1/conversations/:cid?before=<message id>: its messages, newest first.
// Reading the newest page marks the conversation read.
func (s *Server) getConversation(c *gin.Context) {
	cc, ok := s.loadConversation(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	before, _ := strconv.ParseInt(c.Query("before"), 10, 64)
	rows, err := s.q.ListMessages(ctx, store.ListMessagesParams{ConversationID: cc.ID, Before: before, MaxRows: messagesPage + 1})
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
		m := messageResponse{ID: r.ID, Mine: r.SenderID == cc.me.UserID, Body: r.Body, CreatedAt: r.CreatedAt}
		if r.SenderHandle.Valid {
			m.Sender = &personRef{Handle: r.SenderHandle.String, DisplayName: r.SenderName.String}
		}
		if r.ServiceID.Valid {
			m.Service = &messageService{
				ID: r.ServiceID.Int64, Name: r.ServiceName.String, Category: r.ServiceCategory.String,
				WorkshopSlug: r.ServiceWorkshopSlug.String, WorkshopName: r.ServiceWorkshopName.String,
			}
		}
		out = append(out, m)
	}
	if before == 0 && len(rows) > 0 && rows[0].ID > cc.LastReadID {
		if err := s.q.MarkConversationRead(ctx, store.MarkConversationReadParams{
			ConversationID: cc.ID, UserID: cc.me.UserID, LastReadID: rows[0].ID,
		}); err != nil {
			internalError(c, err)
			return
		}
	}
	blocked, err := s.blockedByMe(ctx, cc)
	if err != nil {
		internalError(c, err)
		return
	}
	why, err := s.cannotReply(ctx, s.q, cc)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, gin.H{
		"id": cc.ID, "kind": cc.Kind,
		"other":    otherPerson(cc.OtherID, cc.OtherHandle, cc.OtherName),
		"workshop": s.workshopRef(cc.WorkshopSlug, cc.WorkshopName, cc.WorkshopLogoKey),
		"as_staff": cc.asStaff(), "blocked": blocked,
		// Why the caller cannot write here ("" when they can).
		"cannot_reply": why,
		"messages":     out, "has_more": more,
	})
}

var errTooManyConversations = errors.New("too many new conversations")

func tooManyConversations(c *gin.Context) {
	apiError(c, http.StatusTooManyRequests, "too_many",
		fmt.Sprintf("You can start at most %d new conversations a day. Please try again tomorrow.", maxNewConversationsPerDay))
}

// mayStart refuses a new conversation past the day's limit. Runs in tx.
func mayStart(ctx context.Context, q *store.Queries, me int64) error {
	n, err := q.CountConversationsStartedSince(ctx, store.CountConversationsStartedSinceParams{
		StartedBy: me, Since: time.Now().Add(-24 * time.Hour),
	})
	if err == nil && n >= maxNewConversationsPerDay {
		err = errTooManyConversations
	}
	return err
}

// POST /v1/conversations {to, service_id, body}: write to someone (by
// handle), or ask a workshop about one of its services. Continues the
// conversation already there.
func (s *Server) startConversation(c *gin.Context) {
	var in struct {
		To        string `json:"to"`
		ServiceID int64  `json:"service_id"`
		Body      string `json:"body"`
	}
	body, ok := bindMessageBody(c, &in, &in.Body)
	if !ok {
		return
	}
	switch {
	case in.ServiceID != 0:
		s.askAboutService(c, in.ServiceID, body)
	case strings.TrimSpace(in.To) != "":
		s.writeToPerson(c, in.To, body)
	default:
		apiError(c, http.StatusBadRequest, "invalid", "Choose who the message is for.")
	}
}

func (s *Server) askAboutService(c *gin.Context, serviceID int64, body string) {
	svc, wc, ok := s.loadServiceID(c, serviceID)
	if !ok {
		return
	}
	if wc.role.Can(workshop.EditSettings) {
		apiError(c, http.StatusBadRequest, "self", "You answer for this workshop: this is one of its own services.")
		return
	}
	ctx := c.Request.Context()
	me := wc.user.UserID
	var convID int64
	var why string
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		conv, err := q.FindWorkshopConversation(ctx, store.FindWorkshopConversationParams{WorkshopID: wc.w.ID, AskerID: me})
		if isNotFound(err) {
			if err := mayStart(ctx, q, me); err != nil {
				return err
			}
			conv, err = q.CreateWorkshopConversation(ctx, store.CreateWorkshopConversationParams{WorkshopID: wc.w.ID, AskerID: me})
		}
		if err != nil {
			return err
		}
		cc := convCtx{me: wc.user, GetConversationRow: store.GetConversationRow{
			ID: conv.ID, Kind: conv.Kind, WorkshopID: conv.WorkshopID, AskerID: conv.AskerID,
		}}
		if why, err = s.cannotReply(ctx, q, cc); err != nil || why != "" {
			return err
		}
		convID = conv.ID
		_, err = s.send(ctx, tx, q, conv, me, body, pgtype.Int8{Int64: svc.ID, Valid: true}, wc.w.Name)
		return err
	})
	switch {
	case errors.Is(err, errTooManyConversations):
		tooManyConversations(c)
	case err != nil:
		internalError(c, err)
	case why != "":
		apiError(c, http.StatusForbidden, "cannot_message", why)
	default:
		c.JSON(http.StatusCreated, gin.H{"id": convID})
	}
}

func (s *Server) writeToPerson(c *gin.Context, handle, body string) {
	me, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	p, err := s.q.GetProfileByHandle(ctx, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(handle), "@")))
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Nobody has that handle.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	to := p.UserID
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
	err = s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		conv, err := q.FindConversation(ctx, store.FindConversationParams{UserLow: low, UserHigh: high})
		if isNotFound(err) {
			if err := mayStart(ctx, q, me.UserID); err != nil {
				return err
			}
			conv, err = q.CreateConversation(ctx, store.CreateConversationParams{UserLow: low, UserHigh: high, StartedBy: me.UserID})
		}
		if err != nil {
			return err
		}
		// Both sides (a no-op once they are there).
		for _, u := range []int64{me.UserID, to} {
			if err := q.AddConversationMember(ctx, store.AddConversationMemberParams{ConversationID: conv.ID, UserID: u}); err != nil {
				return err
			}
		}
		convID = conv.ID
		_, err = s.send(ctx, tx, q, conv, me.UserID, body, pgtype.Int8{}, "")
		return err
	})
	switch {
	case errors.Is(err, errTooManyConversations):
		tooManyConversations(c)
	case err != nil:
		internalError(c, err)
	default:
		c.JSON(http.StatusCreated, gin.H{"id": convID})
	}
}

// POST /v1/conversations/:cid/messages {body}: reply.
func (s *Server) replyInConversation(c *gin.Context) {
	cc, ok := s.loadConversation(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	body, ok := bindMessageBody(c, &in, &in.Body)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var sent store.Message
	var why string
	err := s.inTx(ctx, func(tx pgx.Tx, q *store.Queries) error {
		var err error
		if why, err = s.cannotReply(ctx, q, cc); err != nil || why != "" {
			return err
		}
		conv := store.Conversation{ID: cc.ID, Kind: cc.Kind, WorkshopID: cc.WorkshopID, AskerID: cc.AskerID}
		if !cc.isWorkshop() {
			low, high := pair(cc.me.UserID, cc.OtherID.Int64)
			conv.UserLow, conv.UserHigh = pgtype.Int8{Int64: low, Valid: true}, pgtype.Int8{Int64: high, Valid: true}
		}
		sent, err = s.send(ctx, tx, q, conv, cc.me.UserID, body, pgtype.Int8{}, cc.WorkshopName.String)
		return err
	})
	switch {
	case err != nil:
		internalError(c, err)
	case why != "":
		apiError(c, http.StatusForbidden, "cannot_message", why)
	default:
		c.JSON(http.StatusCreated, messageResponse{ID: sent.ID, Mine: true, Body: sent.Body, CreatedAt: sent.CreatedAt})
	}
}

// PUT /v1/conversations/:cid/block, DELETE to unblock. Two people: the other
// person. The asker: the workshop. Its owner and admins: the asker, who can
// then no longer write to or ask this workshop. Nobody is told.
func (s *Server) blockInConversation(c *gin.Context) {
	cc, ok := s.loadConversation(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	unblock := c.Request.Method == http.MethodDelete
	var err error
	switch {
	case !cc.isWorkshop() && !cc.OtherID.Valid, cc.isWorkshop() && !cc.WorkshopID.Valid:
		apiError(c, http.StatusGone, "gone", "There is nobody left to block here.")
		return
	case !cc.isWorkshop() && unblock:
		err = s.q.UnblockPerson(ctx, store.UnblockPersonParams{BlockerID: cc.me.UserID, BlockedID: cc.OtherID.Int64})
	case !cc.isWorkshop():
		err = s.q.BlockPerson(ctx, store.BlockPersonParams{BlockerID: cc.me.UserID, BlockedID: cc.OtherID.Int64})
	case unblock:
		err = s.q.UnblockWorkshopPair(ctx, store.UnblockWorkshopPairParams{WorkshopID: cc.WorkshopID.Int64, UserID: cc.AskerID.Int64, ByWorkshop: cc.asStaff()})
	default:
		err = s.q.BlockWorkshopPair(ctx, store.BlockWorkshopPairParams{WorkshopID: cc.WorkshopID.Int64, UserID: cc.AskerID.Int64, ByWorkshop: cc.asStaff()})
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// PUT /v1/conversations/:cid/hide: off the caller's list until a newer
// message (the others still see it).
func (s *Server) hideConversation(c *gin.Context) {
	cc, ok := s.loadConversation(c)
	if !ok {
		return
	}
	if err := s.q.HideConversation(c.Request.Context(), store.HideConversationParams{ConversationID: cc.ID, UserID: cc.me.UserID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// POST /v1/messages/:mid/report {reason}: tell the a09f team about a message
// someone else sent. Reporting twice changes nothing.
func (s *Server) reportMessage(c *gin.Context) {
	me, _ := authn.FromContext(c)
	ctx := c.Request.Context()
	notFound := func() { apiError(c, http.StatusNotFound, "not_found", "Message not found.") }
	id, err := strconv.ParseInt(c.Param("mid"), 10, 64)
	if err != nil || id <= 0 {
		notFound()
		return
	}
	msg, err := s.q.GetMessage(ctx, id)
	if isNotFound(err) {
		notFound()
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	if _, err := s.q.GetConversation(ctx, store.GetConversationParams{ID: msg.ConversationID, Viewer: me.UserID}); err != nil {
		if isNotFound(err) {
			notFound()
			return
		}
		internalError(c, err)
		return
	}
	if msg.SenderID == me.UserID {
		apiError(c, http.StatusBadRequest, "own", "You cannot report your own message.")
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&in)
	reason := strings.TrimSpace(in.Reason)
	if r := []rune(reason); len(r) > 500 {
		reason = string(r[:500])
	}
	if err := s.q.AddMessageReport(ctx, store.AddMessageReportParams{
		MessageID: id, ReporterID: pgtype.Int8{Int64: me.UserID, Valid: true}, Reason: reason,
	}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
