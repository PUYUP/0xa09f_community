package httpapi

import (
	"a09f/api/internal/authn"
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/imaging"
	"a09f/api/internal/qty"
	"a09f/api/internal/store"
	"a09f/api/internal/workshop"
)

// A device's or tool's logbook: dated entries of what was done or found,
// optionally with a repair status change (devices). Read by whoever can see
// the item, written by the workshop's members; an entry is changed or
// removed by its author or a workshop admin.

const maxLogBody = 20000

type logEntryResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title,omitempty"`
	Body      string    `json:"body"`
	Status    *string   `json:"status,omitempty"` // the new repair status, when the entry changed it
	Milestone bool      `json:"milestone,omitempty"`
	WorkedAt  time.Time `json:"worked_at"`  // when the work was done (the logbook's order)
	CreatedAt time.Time `json:"created_at"` // when it was written
	UpdatedAt time.Time `json:"updated_at"`
	By        string    `json:"by"`
	CanEdit   bool      `json:"can_edit"`
	// Also what was handed over with the item, which cannot be changed.
	CanDelete bool `json:"can_delete"`
	// The job it was for, whether it finished it, and how many minutes it took
	// (absent: none, not said, or not shown to this viewer; see jobs.go).
	Job         *entryJob `json:"job,omitempty"`
	FinishedJob bool      `json:"finished_job,omitempty"`
	Minutes     int32     `json:"minutes,omitempty"`
	// Vehicles: what the odometer showed.
	Odometer *distance `json:"odometer,omitempty"`
	// What was taken out and fitted (see log_parts.go): members, and visitors
	// where the workshop shows its parts.
	Parts []logPart `json:"parts,omitempty"`
	// Photos of what was found or done.
	Photos []logPhoto `json:"photos,omitempty"`
	// Attached files (PDFs, logs, archives, etc.).
	Attachments []logAttachment `json:"attachments,omitempty"`
	// Tools used (each tool keeps the list of jobs it was used on).
	Tools []logTool `json:"tools,omitempty"`
	// Parts found needed (members only): they went onto the item's parts needed.
	Needed []logNeeded `json:"needed,omitempty"`
	// Comments (visible ones), likes and whether the viewer liked it; and the
	// comment to show under it in lists (pinned, helped, most liked, first).
	Comments   int32       `json:"comments"`
	Likes      int32       `json:"likes"`
	Liked      bool        `json:"liked,omitempty"`
	TopComment *topComment `json:"top_comment,omitempty"`
	// An entry that finished a repair or project, with a photo: that photo
	// beside the item's first one, before and after.
	BeforeAfter *beforeAfter `json:"before_after,omitempty"`
}

// beforeAfterShown: a finished repair's entry paired with the item's first
// photo ("before") and its own ("after"). Off: people found it showing on
// its own, unasked. The code stays for a later, chosen version.
const beforeAfterShown = false

type beforeAfter struct {
	Before logPhoto `json:"before"`
	After  logPhoto `json:"after"`
}

type topComment struct {
	ID        int64          `json:"id"`
	Author    *commentAuthor `json:"author,omitempty"`
	Body      string         `json:"body"`
	CreatedAt time.Time      `json:"created_at"`
	Helped    bool           `json:"helped,omitempty"`
	Pinned    bool           `json:"pinned,omitempty"`
}

type logNeeded struct {
	PartID   int64   `json:"part_id"`
	PartName string  `json:"part_name"`
	Quantity qty.Qty `json:"quantity"`
	Unit     string  `json:"unit"`
	Note     string  `json:"note,omitempty"` // where it goes ("C12, C13")
}

type logTool struct {
	ToolID   int64  `json:"tool_id"`
	ToolName string `json:"tool_name"`
}

// toolList checks the tools of an entry: at most 20, each once, never the
// item itself; on a problem it answers.
func toolList(c *gin.Context, ids []int64, self int64) ([]int64, bool) {
	var out []int64
	seen := map[int64]bool{}
	for _, id := range ids {
		if id <= 0 || id == self {
			apiError(c, http.StatusBadRequest, "invalid", "Choose other tools of this workshop.")
			return nil, false
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) > maxPartsPerEntry {
		apiError(c, http.StatusBadRequest, "invalid", "An entry can list at most 20 tools.")
		return nil, false
	}
	return out, true
}

// setEntryTools makes an entry's tools exactly these (checked to be the workshop's tools).
func (s *Server) setEntryTools(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, entryID int64, ids []int64) ([]logTool, error) {
	if err := q.ClearLogEntryTools(ctx, entryID); err != nil {
		return nil, err
	}
	var out []logTool
	for _, id := range ids {
		var workshopID int64
		if ac.w != nil {
			workshopID = ac.w.ID
		}
		t, err := q.GetWorkshopTool(ctx, store.GetWorkshopToolParams{ID: id, WorkshopID: pgtype.Int8{Int64: workshopID, Valid: true}})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "unknown_tool", "Choose tools of this workshop.")
			return nil, errHandled{}
		}
		if err != nil {
			return nil, err
		}
		if err := q.AddLogEntryTool(ctx, store.AddLogEntryToolParams{EntryID: entryID, AssetID: ac.a.ID, ToolID: id}); err != nil {
			return nil, err
		}
		out = append(out, logTool{ToolID: t.ID, ToolName: t.Name})
	}
	return out, nil
}

type partLine struct {
	PartID   int64   `json:"part_id"`
	Quantity qty.Qty `json:"quantity"`
}

// partLines checks parts of the workshop (repeats add up, at most 20) and
// returns them in order with how many of each; on a problem it answers.
func partLines(c *gin.Context, lines []partLine) ([]int64, map[int64]qty.Qty, bool) {
	var ids []int64
	many := map[int64]qty.Qty{}
	for _, p := range lines {
		if p.PartID <= 0 || p.Quantity <= 0 || p.Quantity > maxPerUse {
			apiError(c, http.StatusBadRequest, "invalid", "Each part needs a quantity above 0, at most 10000.")
			return nil, nil, false
		}
		if _, seen := many[p.PartID]; !seen {
			ids = append(ids, p.PartID)
		}
		many[p.PartID] += p.Quantity
	}
	if len(ids) > maxPartsPerEntry {
		apiError(c, http.StatusBadRequest, "invalid", "Add at most 20 parts at a time.")
		return nil, nil, false
	}
	return ids, many, true
}

// neededLine is a part found needed (an entry's, or one added to a list of
// parts needed): how many, and where it goes.
type neededLine struct {
	PartID   int64   `json:"part_id"`
	Quantity qty.Qty `json:"quantity"`
	Note     string  `json:"note"`
}

// neededLines checks parts needed (each part once, at most 20; notes trimmed,
// at most 200 characters); on a problem it answers.
func neededLines(c *gin.Context, lines []neededLine) ([]neededLine, bool) {
	out := make([]neededLine, 0, len(lines))
	seen := map[int64]bool{}
	for _, l := range lines {
		l.Note = strings.TrimSpace(l.Note)
		switch {
		case l.PartID <= 0 || l.Quantity <= 0 || l.Quantity > maxNeeded:
			apiError(c, http.StatusBadRequest, "invalid", "Each part needed needs a quantity above 0.")
			return nil, false
		case utf8.RuneCountInString(l.Note) > 200 || strings.ContainsRune(l.Note, 0):
			apiError(c, http.StatusBadRequest, "invalid", "Where it goes: at most 200 characters.")
			return nil, false
		case seen[l.PartID]:
			apiError(c, http.StatusBadRequest, "invalid", "List each part needed once.")
			return nil, false
		}
		seen[l.PartID] = true
		out = append(out, l)
	}
	if len(out) > maxPartsPerEntry {
		apiError(c, http.StatusBadRequest, "invalid", "An entry can list at most 20 parts needed.")
		return nil, false
	}
	return out, true
}

// addNeeded records an entry's parts needed and adds them to the item's list,
// for the entry's job.
func addNeeded(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx, entryID int64, job pgtype.Int8, lines []neededLine) ([]logNeeded, error) {
	var out []logNeeded
	for _, l := range lines {
		part, err := q.GetWorkshopPartForUpdate(ctx, store.GetWorkshopPartForUpdateParams{ID: l.PartID, WorkshopID: pgtype.Int8{Int64: ac.w.ID, Valid: true}})
		if isNotFound(err) {
			apiError(c, http.StatusBadRequest, "unknown_part", "Choose parts of this workshop.")
			return nil, errHandled{}
		}
		if err != nil {
			return nil, err
		}
		if err := q.AddLogEntryNeeded(ctx, store.AddLogEntryNeededParams{EntryID: entryID, AssetID: ac.a.ID, PartID: l.PartID, Quantity: l.Quantity, Note: l.Note}); err != nil {
			return nil, err
		}
		if err := q.AddToBOM(ctx, store.AddToBOMParams{AssetID: ac.a.ID, PartID: l.PartID, Quantity: l.Quantity, Note: l.Note, JobID: job}); err != nil {
			return nil, err
		}
		out = append(out, logNeeded{PartID: l.PartID, PartName: part.Name, Quantity: l.Quantity, Unit: part.Unit, Note: l.Note})
	}
	return out, nil
}

// takeNeeded undoes an entry's parts needed on the item's list (before they
// change); job: the one the entry was for until now.
func takeNeeded(ctx context.Context, q *store.Queries, ac assetCtx, entryID int64, job pgtype.Int8) error {
	old, err := q.ListLogEntryNeeded(ctx, []int64{entryID})
	if err != nil {
		return err
	}
	for _, o := range old {
		n, err := q.TakeFromBOM(ctx, store.TakeFromBOMParams{AssetID: ac.a.ID, PartID: o.PartID, Quantity: o.Quantity, JobID: job})
		if err != nil {
			return err
		}
		if n == 0 {
			if err := q.DropFromBOM(ctx, store.DropFromBOMParams{AssetID: ac.a.ID, PartID: o.PartID, Quantity: o.Quantity, JobID: job}); err != nil {
				return err
			}
		}
	}
	return q.DeleteLogEntryNeeded(ctx, entryID)
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// stockReason: a part's history says where it went, the entry's title or first line.
func stockReason(body, title string) string {
	if title != "" {
		body = title
	}
	plain := htmlTagRe.ReplaceAllString(body, " ")
	reason := strings.TrimSpace(strings.SplitN(plain, "\n", 2)[0])
	if reason == "" {
		reason = "Logbook entry"
	}
	if r := []rune(reason); len(r) > 200 {
		reason = string(r[:199]) + "…"
	}
	return reason
}

const (
	maxPartsPerEntry = 20
	maxPartsPerUse   = 10000
)

func hasLogbook(kind string) bool { return kind == "device" || kind == "tool" || kind == "project" }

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

// handedOver: written before the item came from someone else (handovers.go).
// It is the history they gave: kept as it was, though an admin can delete it.
func (ac assetCtx) handedOver(createdAt time.Time) bool {
	return ac.a.HandedOverAt.Valid && !createdAt.After(ac.a.HandedOverAt.Time)
}

func cleanLogBody(s string) (string, string) {
	s = strings.TrimSpace(plainSpaces(s))
	if strings.ContainsRune(s, 0) {
		return "", "The text contains characters that cannot be stored."
	}
	if len([]rune(s)) > maxLogBody {
		return "", "A logbook entry can be at most 20000 characters."
	}
	return s, ""
}

// logPage is one page of the item's logbook, newest first: entries older
// than `before` (an entry id; 0 = from the newest), or from entry `from` on.
// It says whether older entries remain.
// job: only that job's entries (0: all).
func (s *Server) logPage(c *gin.Context, ac assetCtx, before, from, job int64, size int32) ([]logEntryResponse, bool, error) {
	rows, err := s.q.ListAssetLogPage(c.Request.Context(), store.ListAssetLogPageParams{
		AssetID: ac.a.ID, Before: before, FromID: from, JobID: job, MaxRows: size + 1,
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	out, err := s.logEntries(c, ac, rows)
	return out, more, err
}

// logEntries are entries as the viewer sees them, with all that belongs to
// them.
func (s *Server) logEntries(c *gin.Context, ac assetCtx, rows []store.ListAssetLogPageRow) ([]logEntryResponse, error) {
	out := make([]logEntryResponse, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		e := logEntryResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
			By: byLabel(r.ByName, r.ByHandle), CanDelete: ac.canManageEntry(r.CreatedBy)}
		e.CanEdit = e.CanDelete && !ac.handedOver(r.CreatedAt)
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		out = append(out, e)
		ids = append(ids, r.ID)
	}
	if err := s.decorateLog(c, out, ids, ac.role.Valid()); err != nil {
		return nil, err
	}
	return out, nil
}

// decorateLog adds to entries (whose ids are given, in order) their photos,
// their tools and the parts they fitted (see log_parts.go for who sees them).
func (s *Server) decorateLog(c *gin.Context, out []logEntryResponse, ids []int64, members bool) error {
	if len(ids) == 0 {
		return nil
	}
	at := make(map[int64]int, len(out))
	for i, e := range out {
		at[e.ID] = i
	}
	details, err := s.q.EntryDetails(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, d := range details {
		if i, ok := at[d.ID]; ok {
			out[i].Title, out[i].Milestone, out[i].WorkedAt = d.Title, d.Milestone, d.WorkedAt
			out[i].Odometer = toDistance(d.Odometer, d.OdometerUnit.String)
			if d.JobID != 0 {
				out[i].Job, out[i].FinishedJob = &entryJob{ID: d.JobID, Name: d.JobName}, d.FinishedJob
			}
			if members || d.HoursShown {
				out[i].Minutes = d.Minutes
			}
		}
	}
	photos, err := s.q.ListLogEntryPhotos(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, p := range photos {
		if i, ok := at[p.EntryID]; ok {
			out[i].Photos = append(out[i].Photos, s.toLogPhoto(p))
		}
	}
	attachments, err := s.q.ListLogEntryAttachments(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, a := range attachments {
		if i, ok := at[a.EntryID]; ok {
			out[i].Attachments = append(out[i].Attachments, s.toLogAttachment(a))
		}
	}
	var pairs []store.ListBeforeAfterRow
	if beforeAfterShown {
		if pairs, err = s.q.ListBeforeAfter(c.Request.Context(), ids); err != nil {
			return err
		}
	}
	for _, p := range pairs {
		if i, ok := at[p.EntryID]; ok {
			out[i].BeforeAfter = &beforeAfter{
				Before: logPhoto{URL: s.store.URL(p.BeforeKey), ThumbURL: s.store.URL(p.BeforeThumb), Width: p.BeforeWidth, Height: p.BeforeHeight, Caption: "Before"},
				After:  logPhoto{URL: s.store.URL(p.AfterKey), ThumbURL: s.store.URL(p.AfterThumb), Width: p.AfterWidth, Height: p.AfterHeight, Caption: "After"},
			}
		}
	}
	tools, err := s.q.ListLogEntryTools(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, t := range tools {
		if i, ok := at[t.EntryID]; ok {
			out[i].Tools = append(out[i].Tools, logTool{ToolID: t.ToolID, ToolName: t.ToolName})
		}
	}
	viewer, _ := authn.FromContext(c)
	stats, err := s.q.EntryCommentStats(c.Request.Context(), store.EntryCommentStatsParams{Viewer: viewer.UserID, EntryIds: ids})
	if err != nil {
		return err
	}
	for _, st := range stats {
		if i, ok := at[st.EntryID]; ok {
			out[i].Comments, out[i].Likes, out[i].Liked = st.Comments, st.Likes, st.Liked
		}
	}
	tops, err := s.q.EntryTopComments(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, tc := range tops {
		if i, ok := at[tc.EntryID]; ok {
			t := &topComment{ID: tc.ID, Body: tc.Body, CreatedAt: tc.CreatedAt, Helped: tc.HelpedAt.Valid, Pinned: tc.PinnedAt.Valid}
			if tc.AuthorHandle != "" {
				t.Author = &commentAuthor{Handle: tc.AuthorHandle, Name: tc.AuthorName}
			}
			out[i].TopComment = t
		}
	}
	parts, err := s.q.ListLogEntryParts(c.Request.Context(), ids)
	if err != nil {
		return err
	}
	for _, p := range parts {
		i, ok := at[p.EntryID]
		if !ok || (!members && !p.Shown) {
			continue
		}
		l := logPart{ID: p.ID, PartName: p.Name, PartNumber: p.PartNumber, Quantity: p.Quantity, Unit: p.Unit, Place: p.Place, Removed: p.Removed, Origin: p.Origin}
		if members && p.PartID != 0 { // the stock is the workshop's own business
			l.PartID, l.Stock = p.PartID, &p.Stock
		}
		out[i].Parts = append(out[i].Parts, l)
	}
	if members { // what is still to buy: members only
		needed, err := s.q.ListLogEntryNeeded(c.Request.Context(), ids)
		if err != nil {
			return err
		}
		for _, n := range needed {
			if i, ok := at[n.EntryID]; ok {
				out[i].Needed = append(out[i].Needed, logNeeded{PartID: n.PartID, PartName: n.PartName, Quantity: n.Quantity, Unit: n.Unit, Note: n.Note})
			}
		}
	}
	return nil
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
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
		return
	}
	var in struct {
		Body            string     `json:"body"`
		Status          string     `json:"status"`
		Parts           []usedLine `json:"parts"`            // parts taken out and fitted (from stock: even below zero)
		PhotoKeys       []string   `json:"photo_keys"`       // uploaded photos (tmp/log-photo/<id>/...)
		PhotoCaptions   []string   `json:"photo_captions"`   // their captions, in the same order (optional)
		AttachmentKeys  []string   `json:"attachment_keys"`  // uploaded attachments (tmp/log-file/<id>/...)
		AttachmentNames []string   `json:"attachment_names"` // their file names, in the same order
		ToolIDs         []int64    `json:"tool_ids"`         // tools used (the workshop\'s, not the item itself)
		// Repairs, projects: parts found needed; they add to its parts needed.
		Needed []neededLine `json:"needed"`
		// Finishing one's working notes: they come first in the text (each
		// with its time, in tz), their photos join the entry, and they end.
		DraftID int64  `json:"draft_id"`
		TZ      string `json:"tz"`
		Title   string `json:"title"`
		// The day the work was done ("2019-04-27", in tz); "" today.
		WorkedOn  string `json:"worked_on"`
		Milestone bool   `json:"milestone"`
		// Ending a repair (status done): how it ended.
		Outcome string `json:"outcome"`
		Reason  string `json:"outcome_reason"`
		// Repairs, projects: the job it was for (0: none), whether the job is
		// done with it; and how long it took (0: not said).
		JobID       int64 `json:"job_id"`
		FinishedJob bool  `json:"finished_job"`
		Minutes     int32 `json:"minutes"`
		// Vehicles: what the odometer showed.
		Odometer *odometerInput `json:"odometer"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	needed, ok := neededLines(c, in.Needed)
	if !ok {
		return
	}
	if len(needed) > 0 && (!hasBOM(ac.a.Kind) || ac.w == nil) {
		apiError(c, http.StatusBadRequest, "no_bom", "Only repairs and projects of a workshop list the parts they need.")
		return
	}
	body, msg := cleanLogBody(in.Body)
	title := ""
	if msg == "" {
		title, msg = cleanEntryTitle(in.Title)
	}
	now := time.Now()
	worked := now
	if msg == "" {
		worked, msg = workedAt(in.WorkedOn, in.TZ, now)
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	work, ok := s.workOf(c, ac, in.JobID, in.FinishedJob, in.Minutes)
	if !ok {
		return
	}
	odo, ok := odometerOf(c, ac.a, in.Odometer)
	if !ok {
		return
	}
	backDated := worked.Before(now)
	var draftNotes []draftNoteRow
	var draftID int64
	if in.DraftID != 0 {
		d, err := s.q.GetLogDraft(c.Request.Context(), in.DraftID)
		if isNotFound(err) || (err == nil && (d.AssetID.Int64 != ac.a.ID || !d.AssetID.Valid || d.AuthorID != ac.user.UserID)) {
			apiError(c, http.StatusNotFound, "not_found", "These notes are no longer open.")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}
		if draftNotes, err = s.q.ListDraftNotes(c.Request.Context(), []int64{d.ID}); err != nil {
			internalError(c, err)
			return
		}
		draftID = d.ID
		// Lines noted one by one (before Notes was the draft) go first; the
		// draft's photos join the entry below.
		var lines []draftNoteRow
		for _, n := range draftNotes {
			if !n.PhotoKey.Valid && n.Body != "" {
				lines = append(lines, n)
			}
		}
		if len(lines) > 0 {
			text := draftText(lines, in.TZ)
			if body != "" {
				text += "\n\n" + body
			}
			if len([]rune(text)) > maxLogBody {
				apiError(c, http.StatusBadRequest, "invalid", "These notes are longer than one entry can be (20000 characters). Post part of them as an entry first.")
				return
			}
			body = text
		}
	}
	notePhotos := 0
	for _, n := range draftNotes {
		if n.PhotoKey.Valid {
			notePhotos++
		}
	}
	// A status that is not a change is no change (back then it may have been one).
	var status pgtype.Text
	if in.Status != "" && !statusesFor(ac.a.Kind)[in.Status] {
		apiError(c, http.StatusBadRequest, "invalid", "Choose a status.")
		return
	}
	if in.Status != "" && (backDated || !ac.a.Status.Valid || ac.a.Status.String != in.Status) {
		status = pgtype.Text{String: in.Status, Valid: true}
	}
	ending := summaryOf(ac.a)
	if in.Outcome != "" {
		if ac.a.Kind != "device" {
			apiError(c, http.StatusBadRequest, "invalid", "Only repairs have an outcome.")
			return
		}
		ending.Outcome, ending.Reason = in.Outcome, in.Reason
		after := ac.a.Status.String
		if in.Status != "" {
			after = in.Status
		}
		if msg := ending.clean(after); msg != "" {
			apiError(c, http.StatusBadRequest, "invalid", msg)
			return
		}
	}
	parts, ok := usedLines(c, in.Parts)
	if !ok {
		return
	}
	if fromStock(parts) && ac.w == nil {
		apiError(c, http.StatusBadRequest, "invalid", "This item no longer belongs to a workshop with parts.")
		return
	}
	if len(in.PhotoKeys)+notePhotos > maxPhotosPerEntry {
		apiError(c, http.StatusBadRequest, "too_many_photos", fmt.Sprintf("An entry can have at most %d photos.", maxPhotosPerEntry))
		return
	}
	if len(in.AttachmentKeys) > maxAttachmentsPerEntry {
		apiError(c, http.StatusBadRequest, "too_many_attachments", fmt.Sprintf("An entry can have at most %d attachments.", maxAttachmentsPerEntry))
		return
	}
	toolIDs, ok := toolList(c, in.ToolIDs, ac.a.ID)
	if !ok {
		return
	}
	if len(toolIDs) > 0 && ac.w == nil {
		apiError(c, http.StatusBadRequest, "invalid", "This item no longer belongs to a workshop with tools.")
		return
	}
	if body == "" && title == "" && in.Outcome == "" && !work.finished && !work.minutes.Valid && !odo.value.Valid && !status.Valid && len(parts) == 0 && len(in.PhotoKeys) == 0 && len(in.AttachmentKeys) == 0 && len(toolIDs) == 0 && len(needed) == 0 {
		apiError(c, http.StatusBadRequest, "empty", "Write what you did or found, change the status, or add parts, photos, or attachments.")
		return
	}
	captions, msg := photoCaptions(in.PhotoCaptions, len(in.PhotoKeys))
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_caption", msg)
		return
	}
	photos, ok := s.storeLogPhotos(c, ac.a.ID, in.PhotoKeys)
	if !ok {
		return
	}
	attachments, ok := s.storeLogAttachments(c, ac.a.ID, in.AttachmentKeys, in.AttachmentNames)
	if !ok {
		for _, p := range photos {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		return
	}
	ctx := c.Request.Context()
	var e store.AssetLogEntry
	var resp logEntryResponse
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		var err error
		if err = q.TouchAsset(ctx, ac.a.ID); err != nil {
			return err
		}
		me := pgtype.Int8{Int64: ac.user.UserID, Valid: true}
		e, err = q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{AssetID: ac.a.ID, Body: body, Status: status, CreatedBy: me,
			Title: title, Milestone: in.Milestone, WorkedAt: pgtype.Timestamptz{Time: worked, Valid: true},
			JobID: work.job, FinishedJob: work.finished, Minutes: work.minutes, Odometer: odo.value, OdometerUnit: odo.unit})
		if err != nil {
			return err
		}
		if err = followJobs(ctx, q, entryWork{}, work, worked); err != nil {
			return err
		}
		if status.Valid {
			if err = followLog(ctx, q, ac.a); err != nil {
				return err
			}
		}
		if in.Outcome != "" {
			if _, err = q.SetOutcome(ctx, ending.params(ac.a.ID)); err != nil {
				return err
			}
		}
		if err := syncTags(ctx, q, e.ContentID, "text", extractTags(body)); err != nil {
			return err
		}
		if len(parts) > 0 {
			if resp.Parts, err = s.saveEntryParts(ctx, c, q, ac, e.ID, stockReason(body, title), worked, parts); err != nil {
				return err
			}
		}
		if len(toolIDs) > 0 {
			if resp.Tools, err = s.setEntryTools(ctx, c, q, ac, e.ID, toolIDs); err != nil {
				return err
			}
		}
		if len(needed) > 0 {
			if resp.Needed, err = addNeeded(ctx, c, q, ac, e.ID, work.job, needed); err != nil {
				return err
			}
		}
		for i, p := range photos {
			added, err := q.AddLogEntryPhoto(ctx, store.AddLogEntryPhotoParams{
				EntryID: e.ID, AssetID: ac.a.ID, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height,
				Caption: captions[i], CreatedBy: me,
			})
			if err != nil {
				return err
			}
			resp.Photos = append(resp.Photos, s.toLogPhoto(logPhotoRow(added)))
		}
		for _, a := range attachments {
			added, err := q.AddLogEntryAttachment(ctx, store.AddLogEntryAttachmentParams{
				EntryID: e.ID, AssetID: ac.a.ID, Key: a.key, Size: a.size, Name: a.name, CreatedBy: me,
			})
			if err != nil {
				return err
			}
			resp.Attachments = append(resp.Attachments, logAttachment{
				ID: added.ID, Name: added.Name, URL: s.store.URL(added.Key), Size: added.Size,
			})
		}
		// The notes' photos join it (each with its note as the caption); the notes end.
		for _, n := range draftNotes {
			if !n.PhotoKey.Valid {
				continue
			}
			added, err := q.AddLogEntryPhoto(ctx, store.AddLogEntryPhotoParams{
				EntryID: e.ID, AssetID: ac.a.ID, Key: n.PhotoKey.String, ThumbKey: n.PhotoThumb.String, Width: n.PhotoW.Int32, Height: n.PhotoH.Int32,
				Caption: excerpt(n.Body, 500), CreatedBy: me,
			})
			if err != nil {
				return err
			}
			resp.Photos = append(resp.Photos, s.toLogPhoto(logPhotoRow(added)))
		}
		if draftID != 0 {
			if err := q.DeleteLogDraft(ctx, draftID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil { // the entry was not saved: neither are its photos or attachments
		for _, p := range photos {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		for _, a := range attachments {
			s.deleteQuietly(a.key)
		}
	}
	if _, handled := err.(errHandled); handled {
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	resp.ID, resp.Body, resp.CreatedAt, resp.UpdatedAt, resp.CanEdit, resp.CanDelete = e.ID, e.Body, e.CreatedAt, e.UpdatedAt, true, true
	resp.Title, resp.Milestone, resp.WorkedAt = e.Title, e.Milestone, e.WorkedAt
	if e.Status.Valid {
		resp.Status = &e.Status.String
	}
	resp.FinishedJob, resp.Minutes, resp.Odometer = e.FinishedJob, e.Minutes.Int32, toDistance(e.Odometer, e.OdometerUnit.String)
	if e.JobID.Valid {
		resp.Job = &entryJob{ID: e.JobID.Int64}
	}
	s.peopleJSON(c, http.StatusCreated, resp)
}

// followLog puts a repair or project at the status of its latest entry that
// has one, by when the work was done: an entry written down later about
// earlier work does not take it back.
func followLog(ctx context.Context, q *store.Queries, a store.Asset) error {
	latest, err := q.LatestLogStatus(ctx, a.ID)
	if isNotFound(err) || (err == nil && a.Status.Valid && a.Status.String == latest) {
		return nil
	}
	if err != nil {
		return err
	}
	return q.SetAssetStatus(ctx, store.SetAssetStatusParams{ID: a.ID, Status: pgtype.Text{String: latest, Valid: true}})
}

// loadLogEntry is loadAsset plus :entry_id, to change it: for its author or an
// admin, and not what someone else handed over.
func (s *Server) loadLogEntry(c *gin.Context) (assetCtx, store.AssetLogEntry, bool) {
	ac, e, ok := s.loadOwnLogEntry(c)
	if ok && ac.handedOver(e.CreatedAt) {
		apiError(c, http.StatusForbidden, "handed_over", "This was written before the item was handed over, so it stays as it is.")
		return ac, e, false
	}
	return ac, e, ok
}

func (s *Server) loadOwnLogEntry(c *gin.Context) (assetCtx, store.AssetLogEntry, bool) {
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
		Body            string   `json:"body"`
		PhotoKeys       []string `json:"photo_keys"`       // photos to add
		PhotoCaptions   []string `json:"photo_captions"`   // their captions, in the same order
		AttachmentKeys  []string `json:"attachment_keys"`  // attachments to add
		AttachmentNames []string `json:"attachment_names"` // their file names, in the same order
		Captions        []struct {
			ID      int64  `json:"id"`
			Caption string `json:"caption"`
		} `json:"captions"` // new captions for photos already in the entry
		// The parts the entry used, all of them (absent: unchanged). The
		// stock follows: more taken, or put back.
		Parts *[]usedLine `json:"parts"`
		// Devices: the repair status the entry records ("" none; absent:
		// unchanged). The device's status follows the latest entry that has one.
		Status *string `json:"status"`
		// The tools the entry used, all of them (absent: unchanged).
		ToolIDs *[]int64 `json:"tool_ids"`
		// The parts it found needed, all of them (absent: unchanged); the
		// item's parts needed follow the difference.
		Needed *[]neededLine `json:"needed"`
		// Absent: unchanged. The day of the work is in tz.
		Title     *string `json:"title"`
		WorkedOn  *string `json:"worked_on"`
		TZ        string  `json:"tz"`
		Milestone *bool   `json:"milestone"`
		// Absent: unchanged. The job and "done with it" go together.
		JobID       *int64 `json:"job_id"`
		FinishedJob bool   `json:"finished_job"`
		Minutes     *int32 `json:"minutes"`
		// Absent: unchanged. Vehicles: what the odometer showed.
		Odometer *odometerInput `json:"odometer"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	was := entryWork{job: e.JobID, finished: e.FinishedJob, minutes: e.Minutes}
	job, minutes := e.JobID.Int64, e.Minutes.Int32
	if in.JobID != nil {
		job = *in.JobID
	} else {
		in.FinishedJob = e.FinishedJob
	}
	if in.Minutes != nil {
		minutes = *in.Minutes
	}
	work, ok := s.workOf(c, ac, job, in.FinishedJob, minutes)
	if !ok {
		return
	}
	odo := odometer{value: e.Odometer, unit: e.OdometerUnit}
	if in.Odometer != nil {
		if in.Odometer.Unit == "" { // the same as it was
			in.Odometer.Unit = e.OdometerUnit.String
		}
		if odo, ok = odometerOf(c, ac.a, in.Odometer); !ok {
			return
		}
	}
	ctx := c.Request.Context()
	have, err := s.q.CountLogEntryPhotos(ctx, e.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	haveAttachments, err := s.q.CountLogEntryAttachments(ctx, e.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	had, err := s.q.ListLogEntryParts(ctx, []int64{e.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	partsAfter := len(had)
	var parts []usedLine
	if in.Parts != nil {
		if parts, ok = usedLines(c, *in.Parts); !ok {
			return
		}
		if fromStock(parts) && ac.w == nil {
			apiError(c, http.StatusBadRequest, "invalid", "This item no longer belongs to a workshop with parts.")
			return
		}
		partsAfter = len(parts)
	}
	toolsAfter := 0
	var toolIDs []int64
	if in.ToolIDs != nil {
		if toolIDs, ok = toolList(c, *in.ToolIDs, ac.a.ID); !ok {
			return
		}
		if len(toolIDs) > 0 && ac.w == nil {
			apiError(c, http.StatusBadRequest, "invalid", "This item no longer belongs to a workshop with tools.")
			return
		}
		toolsAfter = len(toolIDs)
	} else {
		n, err := s.q.CountLogEntryTools(ctx, e.ID)
		if err != nil {
			internalError(c, err)
			return
		}
		toolsAfter = int(n)
	}
	var needed []neededLine
	if in.Needed != nil {
		if needed, ok = neededLines(c, *in.Needed); !ok {
			return
		}
		if len(needed) > 0 && (!hasBOM(ac.a.Kind) || ac.w == nil) {
			apiError(c, http.StatusBadRequest, "no_bom", "Only repairs and projects of a workshop list the parts they need.")
			return
		}
	}
	if in.Needed == nil {
		had, err := s.q.ListLogEntryNeeded(ctx, []int64{e.ID})
		if err != nil {
			internalError(c, err)
			return
		}
		for _, n := range had {
			needed = append(needed, neededLine{PartID: n.PartID, Quantity: n.Quantity, Note: n.Note})
		}
	}
	status := e.Status
	if in.Status != nil {
		switch {
		case *in.Status == "":
			status = pgtype.Text{}
		case statusesFor(ac.a.Kind)[*in.Status]:
			status = pgtype.Text{String: *in.Status, Valid: true}
		default:
			apiError(c, http.StatusBadRequest, "invalid", "Choose a status.")
			return
		}
	}
	body, msg := cleanLogBody(in.Body)
	title, milestone, worked := e.Title, e.Milestone, e.WorkedAt
	if in.Title != nil && msg == "" {
		title, msg = cleanEntryTitle(*in.Title)
	}
	if in.Milestone != nil {
		milestone = *in.Milestone
	}
	if in.WorkedOn != nil && *in.WorkedOn != "" && msg == "" {
		// The same day keeps its time (and its place among that day's entries).
		loc, err := time.LoadLocation(in.TZ)
		if err != nil {
			loc = time.UTC
		}
		if *in.WorkedOn != e.WorkedAt.In(loc).Format(time.DateOnly) {
			worked, msg = workedAt(*in.WorkedOn, in.TZ, time.Now())
		}
	}
	switch {
	case msg != "":
	case int(have)+len(in.PhotoKeys) > maxPhotosPerEntry:
		msg = fmt.Sprintf("An entry can have at most %d photos.", maxPhotosPerEntry)
	case int(haveAttachments)+len(in.AttachmentKeys) > maxAttachmentsPerEntry:
		msg = fmt.Sprintf("An entry can have at most %d attachments.", maxAttachmentsPerEntry)
	case body == "" && title == "" && !work.finished && !work.minutes.Valid && !odo.value.Valid && !status.Valid && have == 0 && len(in.PhotoKeys) == 0 && haveAttachments == 0 && len(in.AttachmentKeys) == 0 && partsAfter == 0 && toolsAfter == 0 && len(needed) == 0:
		msg = "Write what you did or found."
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	captions, msg := photoCaptions(in.PhotoCaptions, len(in.PhotoKeys))
	for i := range in.Captions {
		if msg == "" {
			in.Captions[i].Caption, msg = cleanCaption(in.Captions[i].Caption)
		}
	}
	if msg != "" {
		apiError(c, http.StatusBadRequest, "invalid_caption", msg)
		return
	}
	photos, ok := s.storeLogPhotos(c, ac.a.ID, in.PhotoKeys)
	if !ok {
		return
	}
	attachments, ok := s.storeLogAttachments(c, ac.a.ID, in.AttachmentKeys, in.AttachmentNames)
	if !ok {
		for _, p := range photos {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		return
	}
	var u store.AssetLogEntry
	err = s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		var err error
		if u, err = q.UpdateAssetLogEntry(ctx, store.UpdateAssetLogEntryParams{ID: e.ID, AssetID: ac.a.ID, Body: body, Title: title, Milestone: milestone, WorkedAt: worked,
			JobID: work.job, FinishedJob: work.finished, Minutes: work.minutes, Odometer: odo.value, OdometerUnit: odo.unit}); err != nil {
			return err
		}
		if was.job != work.job || was.finished != work.finished || (work.finished && !worked.Equal(e.WorkedAt)) {
			if err = followJobs(ctx, q, was, work, worked); err != nil {
				return err
			}
		}
		if err := syncTags(ctx, q, e.ContentID, "text", extractTags(body)); err != nil {
			return err
		}
		if in.Parts != nil {
			if _, err := s.saveEntryParts(ctx, c, q, ac, e.ID, stockReason(body, title), worked, parts); err != nil {
				return err
			}
		}
		if !worked.Equal(e.WorkedAt) { // its parts were used when the work was done
			if err := q.MoveEntryParts(ctx, store.MoveEntryPartsParams{EntryID: pgInt8(e.ID), WorkedAt: worked}); err != nil {
				return err
			}
		}
		if in.ToolIDs != nil {
			if _, err := s.setEntryTools(ctx, c, q, ac, e.ID, toolIDs); err != nil {
				return err
			}
		}
		if in.Needed != nil || (was.job != work.job && len(needed) > 0) {
			if err := takeNeeded(ctx, q, ac, e.ID, was.job); err != nil {
				return err
			}
			if _, err := addNeeded(ctx, c, q, ac, e.ID, work.job, needed); err != nil {
				return err
			}
		}
		if status != e.Status {
			if err := q.SetLogEntryStatus(ctx, store.SetLogEntryStatusParams{ID: e.ID, AssetID: ac.a.ID, Status: status}); err != nil {
				return err
			}
			u.Status = status
		}
		if status != e.Status || !worked.Equal(e.WorkedAt) {
			if err := followLog(ctx, q, ac.a); err != nil {
				return err
			}
		}
		for _, cp := range in.Captions { // photos of other entries are simply not matched
			if _, err := q.SetLogPhotoCaption(ctx, store.SetLogPhotoCaptionParams{ID: cp.ID, EntryID: e.ID, Caption: cp.Caption}); err != nil {
				return err
			}
		}
		for i, p := range photos {
			if _, err := q.AddLogEntryPhoto(ctx, store.AddLogEntryPhotoParams{
				EntryID: e.ID, AssetID: ac.a.ID, Key: p.key, ThumbKey: p.thumb, Width: p.width, Height: p.height,
				Caption: captions[i], CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
			}); err != nil {
				return err
			}
		}
		for _, a := range attachments {
			if _, err := q.AddLogEntryAttachment(ctx, store.AddLogEntryAttachmentParams{
				EntryID: e.ID, AssetID: ac.a.ID, Key: a.key, Size: a.size, Name: a.name, CreatedBy: pgtype.Int8{Int64: ac.user.UserID, Valid: true},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		for _, p := range photos {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
		for _, a := range attachments {
			s.deleteQuietly(a.key)
		}
		if _, handled := err.(errHandled); handled {
			return
		}
		internalError(c, err)
		return
	}
	resp := logEntryResponse{ID: u.ID, Title: u.Title, Body: u.Body, Milestone: u.Milestone, WorkedAt: u.WorkedAt, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, CanEdit: true,
		FinishedJob: u.FinishedJob, Minutes: u.Minutes.Int32, Odometer: toDistance(u.Odometer, u.OdometerUnit.String)}
	if u.JobID.Valid {
		resp.Job = &entryJob{ID: u.JobID.Int64}
	}
	if u.Status.Valid {
		resp.Status = &u.Status.String
	}
	s.peopleJSON(c, http.StatusOK, resp)
}

// DELETE /v1/assets/:id/log/:entry_id (the repair status stays as it is)
func (s *Server) deleteAssetLogEntry(c *gin.Context) {
	ac, e, ok := s.loadOwnLogEntry(c)
	if !ok {
		return
	}
	keys, err := s.q.ListLogPhotoKeysOfEntry(c.Request.Context(), e.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	attKeys, err := s.q.ListLogAttachmentKeysOfEntry(c.Request.Context(), e.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	commentKeys, err := s.q.ListCommentPhotoKeysOfEntry(c.Request.Context(), e.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	if _, err := s.q.DeleteAssetLogEntry(c.Request.Context(), store.DeleteAssetLogEntryParams{ID: e.ID, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	for _, k := range keys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
	}
	for _, k := range attKeys {
		s.deleteQuietly(k)
	}
	for _, k := range commentKeys {
		s.deleteQuietly(k.Key)
		s.deleteQuietly(k.ThumbKey)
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
	VehicleType   string    `json:"vehicle_type,omitempty"`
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
		WorkshopID: pgtype.Int8{Int64: wc.w.ID, Valid: true}, Members: wc.role.Valid(), MaxRows: 20,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]workshopLogResponse, 0, len(rows))
	for _, r := range rows {
		e := workshopLogResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, By: byLabel(r.ByName, r.ByHandle),
			AssetID: r.AssetID, AssetKind: r.AssetKind, VehicleType: r.VehicleType, AssetName: r.AssetName}
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			e.CoverThumbURL = &u
		}
		out = append(out, e)
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"entries": out})
}

// ---- logbook photos -------------------------------------------------------------------
//
// Photos in an entry ("the burnt resistor"): uploaded first (presign -> PUT
// to a temporary key), then sent with the entry, which processes them like
// item photos (resized, all metadata such as GPS removed). At most 6.

const maxPhotosPerEntry = 100

type logPhoto struct {
	ID       int64  `json:"id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
	Width    int32  `json:"width"`
	Height   int32  `json:"height"`
	Caption  string `json:"caption"` // optional; also the alt text
	// A drawing (Excalidraw): its scene is kept to edit it again (draft photos say so).
	Scene bool `json:"scene,omitempty"`
}

// photoCaptions tidies the captions sent with new photos (one per key, or
// none); the message is for the first problem.
func photoCaptions(captions []string, n int) ([]string, string) {
	out := make([]string, n)
	if len(captions) > n {
		return nil, "Each caption belongs to one photo."
	}
	for i, c := range captions {
		clean, msg := cleanCaption(c)
		if msg != "" {
			return nil, msg
		}
		out[i] = clean
	}
	return out, ""
}

func tmpLogPhotoPrefix(assetID int64) string { return fmt.Sprintf("tmp/log-photo/%d/", assetID) }

type storedPhoto struct {
	key, thumb    string
	width, height int32
}

// storeLogPhotos processes uploaded photos into final files. On a problem
// with the photos themselves it answers the request and returns ok=false;
// nothing is left behind either way.
func (s *Server) storeLogPhotos(c *gin.Context, assetID int64, keys []string) ([]storedPhoto, bool) {
	return s.storePhotos(c, tmpLogPhotoPrefix(assetID), fmt.Sprintf("logs/%d/", assetID), keys)
}

// storePhotos turns uploads under tmpPrefix into final files under prefix
// (resized, metadata removed): as storeLogPhotos, for any kind of photo.
func (s *Server) storePhotos(c *gin.Context, tmpPrefix, prefix string, keys []string) ([]storedPhoto, bool) {
	ctx := c.Request.Context()
	var done []storedPhoto
	undo := func() {
		for _, p := range done {
			s.deleteQuietly(p.key)
			s.deleteQuietly(p.thumb)
		}
	}
	for _, k := range keys {
		if !strings.HasPrefix(k, tmpPrefix) || strings.Contains(k, "..") || len(k) > 200 {
			undo()
			apiError(c, http.StatusBadRequest, "invalid_key", "Upload the photos first.")
			return nil, false
		}
	}
	// A few at a time (an entry can have many): each is fetched, resized and
	// stored; the order is kept. On any problem every stored one is removed.
	results := make([]storeResult, len(keys)) // status 0: fine
	work := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(photoWorkers, len(keys)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				results[i] = s.storeOnePhoto(ctx, keys[i], prefix)
			}
		}()
	}
	for i := range keys {
		work <- i
	}
	close(work)
	wg.Wait()
	for _, r := range results {
		if r.status == 0 {
			done = append(done, r.p)
		}
	}
	for _, r := range results {
		if r.status == 0 {
			continue
		}
		undo()
		if r.status == http.StatusInternalServerError {
			internalError(c, r.err)
		} else {
			apiError(c, r.status, r.code, r.msg)
		}
		return nil, false
	}
	return done, true
}

// photoWorkers: photos resized at once for one request; photoSlots: at
// once across the whole API, however many requests come in (memory: a
// decoded 12 MP photo is about 50 MB).
const photoWorkers = 3

var photoSlots = make(chan struct{}, 4)

type storeResult = struct {
	p      storedPhoto
	status int
	code   string
	msg    string
	err    error
}

// storeOnePhoto fetches one upload, resizes it, stores the photo and its
// thumbnail under prefix, and removes the upload.
func (s *Server) storeOnePhoto(ctx context.Context, k, prefix string) storeResult {
	select {
	case photoSlots <- struct{}{}:
		defer func() { <-photoSlots }()
	case <-ctx.Done():
		return storeResult{status: http.StatusInternalServerError, err: ctx.Err()}
	}
	raw, err := s.store.Get(ctx, k, imaging.MaxPhotoBytes)
	s.deleteQuietly(k)
	if err != nil {
		return storeResult{status: http.StatusBadRequest, code: "upload_missing", msg: "A photo did not arrive. Please add it again."}
	}
	photo, err := imaging.ProcessPhoto(raw)
	if err != nil {
		if errors.Is(err, imaging.ErrNotAnImage) || errors.Is(err, imaging.ErrTooLarge) || errors.Is(err, imaging.ErrPhotoTooSmall) {
			return storeResult{status: http.StatusBadRequest, code: "invalid_image", msg: capitalize(err.Error()) + "."}
		}
		return storeResult{status: http.StatusInternalServerError, err: err}
	}
	base := prefix + randomHex(8)
	p := storedPhoto{key: base + ".jpg", thumb: base + "-thumb.jpg", width: int32(photo.Width), height: int32(photo.Height)}
	if err := s.putPhoto(ctx, p.key, p.thumb, photo); err != nil {
		return storeResult{status: http.StatusInternalServerError, err: err}
	}
	return storeResult{p: p}
}

func (s *Server) toLogPhoto(p logPhotoRow) logPhoto {
	return logPhoto{ID: p.ID, URL: s.store.URL(p.Key), ThumbURL: s.store.URL(p.ThumbKey), Width: p.Width, Height: p.Height, Caption: p.Caption, Scene: p.Scene}
}

// POST /v1/assets/:id/log/photos/upload {content_type, size} -> a presigned PUT
func (s *Server) presignLogPhoto(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if !hasLogbook(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_logbook", "Parts have no logbook.")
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
	up, err := s.store.PresignPut(c.Request.Context(), tmpLogPhotoPrefix(ac.a.ID)+randomHex(16), in.ContentType, in.Size)
	if err != nil {
		internalError(c, err)
		return
	}
	s.peopleJSON(c, http.StatusOK, up)
}

// DELETE /v1/assets/:id/log/:entry_id/photos/:photo_id (its author or an admin)
func (s *Server) deleteLogPhoto(c *gin.Context) {
	_, e, ok := s.loadLogEntry(c)
	if !ok {
		return
	}
	pid, ok := photoIDParam(c)
	if !ok {
		return
	}
	keys, err := s.q.DeleteLogEntryPhoto(c.Request.Context(), store.DeleteLogEntryPhotoParams{ID: pid, EntryID: e.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "Photo not found.")
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	s.deleteQuietly(keys.Key)
	s.deleteQuietly(keys.ThumbKey)
	c.Status(http.StatusNoContent)
}

// ---- the workshop's logbook ---------------------------------------------------------------

// workshopLogEntry is an entry of the workshop's logbook, with its item.
type workshopLogEntry struct {
	logEntryResponse
	AssetID       int64   `json:"asset_id"`
	AssetKind     string  `json:"asset_kind"`
	AssetField    string  `json:"asset_field,omitempty"`
	VehicleType   string  `json:"vehicle_type,omitempty"`
	AssetName     string  `json:"asset_name"`
	AssetStatus   string  `json:"asset_status,omitempty"`
	CoverThumbURL *string `json:"cover_thumb_url"`
	// Lists across workshops (a device model's page): where it lives.
	WorkshopSlug string `json:"workshop_slug,omitempty"`
}

const workshopLogPageSize = 20

// GET /v1/workshops/:slug/logbook?before=&kind=&open=1&photos=1: a page of all
// the logbook entries of the workshop's devices, projects and tools, newest
// first, with the total. kind: device, project or tool only; open: devices not
// done and projects not working yet; photos: entries with photos. Entries are
// read here and written (and changed) on their item.
func (s *Server) listWorkshopLogbook(c *gin.Context) {
	wc, ok := s.loadWorkshop(c)
	if !ok {
		return
	}
	q, ok := bindPage(c)
	if !ok {
		return
	}
	open, photos, kind := c.Query("open") == "1", c.Query("photos") == "1", c.Query("kind")
	if kind != "" && !hasLogbook(kind) {
		apiError(c, http.StatusBadRequest, "invalid", "Unknown kind.")
		return
	}
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	w := pgtype.Int8{Int64: wc.w.ID, Valid: true}
	size := q.size(workshopLogPageSize)
	rows, err := s.q.ListWorkshopLogPage(ctx, store.ListWorkshopLogPageParams{
		WorkshopID: w, Members: wc.role.Valid(), Kind: kind, Field: field, OpenOnly: open, WithPhotos: photos, Before: q.Before, MaxRows: size + 1,
	})
	if err != nil {
		internalError(c, err)
		return
	}
	more := len(rows) > int(size)
	if more {
		rows = rows[:size]
	}
	total, err := s.q.CountWorkshopLog(ctx, store.CountWorkshopLogParams{WorkshopID: w, Members: wc.role.Valid(), Kind: kind, Field: field, OpenOnly: open, WithPhotos: photos})
	if err != nil {
		internalError(c, err)
		return
	}
	entries := make([]logEntryResponse, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		e := logEntryResponse{ID: r.ID, Body: r.Body, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, By: byLabel(r.ByName, r.ByHandle)}
		if r.Status.Valid {
			e.Status = &r.Status.String
		}
		entries = append(entries, e)
		ids = append(ids, r.ID)
	}
	if err := s.decorateLog(c, entries, ids, wc.role.Valid()); err != nil {
		internalError(c, err)
		return
	}
	out := make([]workshopLogEntry, 0, len(rows))
	for i, r := range rows {
		we := workshopLogEntry{logEntryResponse: entries[i], AssetID: r.AssetID, AssetKind: r.AssetKind, AssetField: r.AssetField, VehicleType: r.VehicleType, AssetName: r.AssetName, AssetStatus: r.AssetStatus}
		if r.CoverThumbKey != "" {
			u := s.store.URL(r.CoverThumbKey)
			we.CoverThumbURL = &u
		}
		out = append(out, we)
	}
	s.peopleJSON(c, http.StatusOK, gin.H{"entries": out, "has_more": more, "total": total, "can_write": wc.role.Can(workshop.EditContent)})
}
