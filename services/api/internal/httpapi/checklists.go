package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Checklists: what is gone through on a repair or project, one thing after
// the other ("Received", "Final test"), each passed, failed or not needed.
//
// Finishing a list writes what it found into the logbook, what failed first,
// and closes it: it then says what was found that day. To check again, start
// a new one from it. Ready lists: checklist_templates.go.

const (
	maxChecklists = 40
	maxCheckItems = 200
)

var checkResults = map[string]bool{"": true, "pass": true, "fail": true, "na": true}

type checkItem struct {
	ID      int64  `json:"id,omitempty"` // absent: a new one
	Section string `json:"section,omitempty"`
	Text    string `json:"text"`
	Result  string `json:"result"` // pass, fail, na (not needed); "": not checked yet
	Value   string `json:"value,omitempty"`
	Note    string `json:"note,omitempty"`
}

type checklist struct {
	ID         int64       `json:"id"`
	Name       string      `json:"name"`
	Note       string      `json:"note,omitempty"`
	Job        *entryJob   `json:"job,omitempty"`
	Version    int32       `json:"version"`
	Items      []checkItem `json:"items"`
	Checked    int         `json:"checked"`
	Failed     int         `json:"failed"`
	FinishedAt *time.Time  `json:"finished_at,omitempty"`
	FinishedBy string      `json:"finished_by,omitempty"`
	ByHandle   string      `json:"finished_by_handle,omitempty"`
	EntryID    int64       `json:"entry_id,omitempty"` // what it found, in the logbook
	UpdatedAt  time.Time   `json:"updated_at"`
}

func toCheckItem(r store.ChecklistItem) checkItem {
	return checkItem{ID: r.ID, Section: r.Section, Text: r.Text, Result: r.Result, Value: r.Value, Note: r.Note}
}

// GET /v1/assets/:id/checklists: those still open first.
func (s *Server) listChecklists(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	out, err := s.itemChecklists(c.Request.Context(), ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"checklists": out})
}

func (s *Server) itemChecklists(ctx context.Context, item int64) ([]checklist, error) {
	lists, err := s.q.ListChecklists(ctx, item)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListChecklistItems(ctx, item)
	if err != nil {
		return nil, err
	}
	byList := map[int64][]checkItem{}
	for _, r := range rows {
		byList[r.ChecklistID] = append(byList[r.ChecklistID], toCheckItem(r))
	}
	out := make([]checklist, 0, len(lists))
	for _, r := range lists {
		k := checklist{ID: r.ID, Name: r.Name, Note: r.Note, Version: r.Version, Items: byList[r.ID], EntryID: r.LogEntryID.Int64, UpdatedAt: r.UpdatedAt}
		if k.Items == nil {
			k.Items = []checkItem{}
		}
		for _, i := range k.Items {
			if i.Result != "" {
				k.Checked++
			}
			if i.Result == "fail" {
				k.Failed++
			}
		}
		if r.JobID.Valid {
			k.Job = &entryJob{ID: r.JobID.Int64, Name: r.JobName}
		}
		if r.FinishedAt.Valid {
			k.FinishedAt, k.FinishedBy, k.ByHandle = &r.FinishedAt.Time, r.ByName, r.ByHandle
		}
		out = append(out, k)
	}
	return out, nil
}

// GET /v1/assets/:id/checklists/start: what a new one can start from, for
// this kind of item: ready lists, and the workshop's own.
func (s *Server) checklistStarts(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	ready := []checklistTemplate{}
	for _, t := range checklistTemplates {
		if t.fits(ac.a) {
			ready = append(ready, t)
		}
	}
	own := []ownStart{}
	if ac.w != nil {
		rows, err := s.q.ListOwnChecklists(c.Request.Context(), store.ListOwnChecklistsParams{WorkshopID: ac.w.ID, Field: ac.a.Field})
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

// ---- changing them ------------------------------------------------------------------------

type checklistInput struct {
	Name    string      `json:"name"`
	Note    string      `json:"note"`
	JobID   int64       `json:"job_id"` // 0: none
	Items   []checkItem `json:"items"`  // only what they say; results: updateCheckItem
	Version int32       `json:"version"`
	// When adding, instead of items: a ready list, or one of the workshop's
	// without its results.
	Template string `json:"template"`
	CopyID   int64  `json:"copy_id"`
}

func (in *checklistInput) clean() string {
	var ok bool
	if in.Name, ok = oneLine(in.Name, 120); !ok || in.Name == "" {
		return "Give the checklist a name, at most 120 characters."
	}
	in.Note = strings.TrimSpace(plainSpaces(strings.ReplaceAll(in.Note, "\r\n", "\n")))
	if len([]rune(in.Note)) > 2000 || strings.ContainsRune(in.Note, 0) {
		return "The note can be at most 2000 characters."
	}
	items := make([]checkItem, 0, len(in.Items))
	for _, i := range in.Items {
		if i.Section, ok = oneLine(i.Section, 60); !ok {
			return "The name of a section can be at most 60 characters."
		}
		if i.Text, ok = oneLine(i.Text, 200); !ok {
			return "What is checked can be at most 200 characters."
		}
		if i.Text != "" {
			items = append(items, i)
		}
	}
	in.Items = items
	if len(items) == 0 {
		return "Add at least one thing to check."
	}
	if len(items) > maxCheckItems {
		return fmt.Sprintf("A checklist can have at most %d things to check.", maxCheckItems)
	}
	return ""
}

// startItems fills a new list from a ready one or from one of the workshop's.
func (s *Server) startItems(c *gin.Context, ac assetCtx, in *checklistInput) bool {
	switch {
	case in.Template != "":
		i := slices.IndexFunc(checklistTemplates, func(t checklistTemplate) bool { return t.ID == in.Template && t.fits(ac.a) })
		if i < 0 {
			apiError(c, http.StatusBadRequest, "unknown_template", "Choose a checklist for this kind of item.")
			return false
		}
		if in.Name == "" {
			in.Name = checklistTemplates[i].Name
		}
		in.Items = checklistTemplates[i].items()
	case in.CopyID != 0:
		var rows []store.ChecklistItem
		var err error
		if ac.w != nil {
			rows, err = s.q.CopyableChecklistItems(c.Request.Context(), store.CopyableChecklistItemsParams{ID: in.CopyID, WorkshopID: ac.w.ID, Field: ac.a.Field})
		}
		if err != nil {
			internalError(c, err)
			return false
		}
		if len(rows) == 0 {
			apiError(c, http.StatusBadRequest, "unknown_checklist", "That checklist is not in this workshop, or is for the other field of work.")
			return false
		}
		in.Items = nil
		for _, r := range rows {
			in.Items = append(in.Items, checkItem{Section: r.Section, Text: r.Text})
		}
	}
	return true
}

// readChecklist reads and checks a list as sent, with its job.
func (s *Server) readChecklist(c *gin.Context, adding bool) (ac assetCtx, in checklistInput, job pgtype.Int8, ok bool) {
	if ac, ok = s.loadWork(c); !ok {
		return
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return ac, in, job, false
	}
	if adding && !s.startItems(c, ac, &in) {
		return ac, in, job, false
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return ac, in, job, false
	}
	job, ok = s.chosenJob(c, ac, in.JobID)
	return
}

// POST /v1/assets/:id/checklists
func (s *Server) addChecklist(c *gin.Context) {
	ac, in, job, ok := s.readChecklist(c, true)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time, for the limit
			return err
		}
		n, err := q.CountChecklists(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if n >= maxChecklists {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("An item can have at most %d checklists.", maxChecklists))
			return errHandled{}
		}
		k, err := q.AddChecklist(ctx, store.AddChecklistParams{AssetID: ac.a.ID, JobID: job, Name: in.Name, Note: in.Note, CreatedBy: pgInt8(ac.user.UserID)})
		if err != nil {
			return err
		}
		id = k.ID
		for i, item := range in.Items {
			if err := q.AddChecklistItem(ctx, store.AddChecklistItemParams{ChecklistID: id, Position: int32(i), Section: item.Section, Text: item.Text}); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

// openChecklist locks the list :list_id, which must not be finished yet.
func openChecklist(ctx context.Context, c *gin.Context, q *store.Queries, ac assetCtx) (store.Checklist, error) {
	k, err := q.GetChecklistForUpdate(ctx, store.GetChecklistForUpdateParams{ID: idParam(c, "list_id"), AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "That checklist is no longer on this item.")
		return k, errHandled{}
	}
	if err == nil && k.FinishedAt.Valid {
		apiError(c, http.StatusConflict, "finished", "This checklist is finished. Run it again to check once more.")
		return k, errHandled{}
	}
	return k, err
}

// PUT /v1/assets/:id/checklists/:list_id: what is checked, the whole list.
// Items sent with their id keep their result. 409 when someone else changed
// the list since it was read.
func (s *Server) updateChecklist(c *gin.Context) {
	ac, in, job, ok := s.readChecklist(c, false)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	changed := func() error {
		apiError(c, http.StatusConflict, "changed", "Someone else changed this checklist meanwhile. Reload the page to see it, then make your change again.")
		return errHandled{}
	}
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		k, err := openChecklist(ctx, c, q, ac)
		if err != nil {
			return err
		}
		if k.Version != in.Version {
			return changed()
		}
		keep := []int64{}
		for _, i := range in.Items {
			if i.ID != 0 && !slices.Contains(keep, i.ID) {
				keep = append(keep, i.ID)
			}
		}
		if err := q.KeepChecklistItems(ctx, store.KeepChecklistItemsParams{ChecklistID: k.ID, Ids: keep}); err != nil {
			return err
		}
		moved := map[int64]bool{}
		for at, i := range in.Items {
			if i.ID == 0 || moved[i.ID] {
				if err := q.AddChecklistItem(ctx, store.AddChecklistItemParams{ChecklistID: k.ID, Position: int32(at), Section: i.Section, Text: i.Text}); err != nil {
					return err
				}
				continue
			}
			moved[i.ID] = true
			n, err := q.MoveChecklistItem(ctx, store.MoveChecklistItemParams{ID: i.ID, ChecklistID: k.ID, Position: int32(at), Section: i.Section, Text: i.Text})
			if err != nil {
				return err
			}
			if n == 0 {
				return changed()
			}
		}
		if err := q.SetChecklist(ctx, store.SetChecklistParams{ID: k.ID, JobID: job, Name: in.Name, Note: in.Note}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusOK, gin.H{"version": in.Version + 1})
	}
}

// PATCH /v1/assets/:id/checklists/:list_id/items/:item_id {"result", "value",
// "note"}: what is sent changes.
func (s *Server) updateCheckItem(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	var in struct {
		Result *string `json:"result"`
		Value  *string `json:"value"`
		Note   *string `json:"note"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.Result == nil && in.Value == nil && in.Note == nil) {
		apiError(c, http.StatusBadRequest, "invalid_json", "Say what changes: the result, the value or the note.")
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		k, err := openChecklist(ctx, c, q, ac)
		if err != nil {
			return err
		}
		rows, err := q.ItemsOfChecklist(ctx, k.ID)
		if err != nil {
			return err
		}
		id := idParam(c, "item_id")
		i := slices.IndexFunc(rows, func(r store.ChecklistItem) bool { return r.ID == id })
		if i < 0 {
			apiError(c, http.StatusNotFound, "not_found", "That is no longer on the checklist. Reload the page.")
			return errHandled{}
		}
		set := toCheckItem(rows[i])
		if in.Result != nil {
			set.Result = *in.Result
		}
		if in.Value != nil {
			set.Value = *in.Value
		}
		if in.Note != nil {
			set.Note = *in.Note
		}
		if msg := set.cleanResult(); msg != "" {
			apiError(c, http.StatusBadRequest, "invalid", msg)
			return errHandled{}
		}
		if _, err := q.CheckItem(ctx, store.CheckItemParams{ID: id, ChecklistID: k.ID, Result: set.Result, Value: set.Value, Note: set.Note}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

func (i *checkItem) cleanResult() string {
	var ok bool
	if !checkResults[i.Result] {
		return "Choose passed, failed or not needed."
	}
	if i.Value, ok = oneLine(i.Value, 60); !ok {
		return "A value can be at most 60 characters."
	}
	if i.Note, ok = oneLine(i.Note, 300); !ok {
		return "A note can be at most 300 characters."
	}
	return ""
}

// DELETE /v1/assets/:id/checklists/:list_id: the entry it wrote stays.
func (s *Server) deleteChecklist(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteChecklist(c.Request.Context(), store.DeleteChecklistParams{ID: idParam(c, "list_id"), AssetID: ac.a.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "That checklist is no longer on this item.")
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- finishing ----------------------------------------------------------------------------

// counted is "12 passed, 1 failed, 2 not needed, 3 not checked".
func counted(items []checkItem) string {
	n := map[string]int{}
	for _, i := range items {
		n[i.Result]++
	}
	var out []string
	for _, r := range []struct{ result, text string }{{"pass", "passed"}, {"fail", "failed"}, {"na", "not needed"}, {"", "not checked"}} {
		if n[r.result] > 0 {
			out = append(out, fmt.Sprintf("%d %s", n[r.result], r.text))
		}
	}
	return strings.Join(out, ", ")
}

// checklistEntry is what a finished list says in the logbook: what failed
// first, then everything, section by section.
func checklistEntry(name, note string, items []checkItem) (title, body string) {
	title = excerpt(name, 120-len([]rune(counted(items)))-3) + ": " + counted(items)
	line := func(i checkItem, where, full bool) string {
		out := "- " + map[string]string{"pass": "✓", "fail": "✗", "na": "–", "": "○"}[i.Result] + " "
		if where && i.Section != "" {
			out += i.Section + ": "
		}
		out += i.Text
		switch i.Result {
		case "na":
			out += " (not needed)"
		case "":
			out += " (not checked)"
		}
		if i.Value != "" {
			out += " (" + i.Value + ")"
		}
		if i.Note != "" && full {
			out += ". " + i.Note
		}
		return out
	}
	write := func(full bool) string {
		var blocks []string
		if note != "" && full {
			blocks = append(blocks, note)
		}
		var failed []string
		for _, i := range items {
			if i.Result == "fail" {
				failed = append(failed, line(i, true, true))
			}
		}
		if len(failed) > 0 {
			blocks = append(blocks, "**Failed**\n"+strings.Join(failed, "\n"))
		}
		var rest []string
		section := ""
		flush := func() {
			if len(rest) > 0 {
				if section != "" {
					rest = append([]string{"**" + section + "**"}, rest...)
				}
				blocks = append(blocks, strings.Join(rest, "\n"))
			}
			rest = nil
		}
		for _, i := range items {
			if i.Section != section {
				flush()
				section = i.Section
			}
			if i.Result != "fail" {
				rest = append(rest, line(i, false, full))
			}
		}
		flush()
		return strings.Join(blocks, "\n\n")
	}
	if body = write(true); len([]rune(body)) > maxLogBody {
		if body = write(false); len([]rune(body)) > maxLogBody { // the list itself still has it all
			body = excerpt(body, maxLogBody-1)
		}
	}
	return title, body
}

// POST /v1/assets/:id/checklists/:list_id/finish {"minutes", "finished_job"}:
// writes the entry and closes the list.
func (s *Server) finishChecklist(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	var in struct {
		Minutes     int32 `json:"minutes"`      // how long it took; 0: not said
		FinishedJob bool  `json:"finished_job"` // the list's job is done with it
	}
	if c.Request.ContentLength != 0 && c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	work, ok := s.workOf(c, ac, 0, false, in.Minutes)
	if !ok {
		return
	}
	ctx, now := c.Request.Context(), time.Now()
	var entry int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		k, err := openChecklist(ctx, c, q, ac)
		if err != nil {
			return err
		}
		rows, err := q.ItemsOfChecklist(ctx, k.ID)
		if err != nil {
			return err
		}
		items := make([]checkItem, 0, len(rows))
		checked := false
		for _, r := range rows {
			items, checked = append(items, toCheckItem(r)), checked || r.Result != ""
		}
		if !checked {
			apiError(c, http.StatusBadRequest, "nothing_checked", "Nothing on this checklist is checked yet.")
			return errHandled{}
		}
		work.job, work.finished = k.JobID, in.FinishedJob && k.JobID.Valid
		title, body := checklistEntry(k.Name, k.Note, items)
		e, err := q.AddAssetLogEntry(ctx, store.AddAssetLogEntryParams{AssetID: ac.a.ID, Body: body, CreatedBy: pgInt8(ac.user.UserID), Title: title,
			WorkedAt: pgtype.Timestamptz{Time: now, Valid: true}, JobID: work.job, FinishedJob: work.finished, Minutes: work.minutes})
		if err != nil {
			return err
		}
		entry = e.ID
		if err := followJobs(ctx, q, entryWork{}, work, now); err != nil {
			return err
		}
		if err := syncTags(ctx, q, e.ContentID, "text", extractTags(body)); err != nil {
			return err
		}
		if err := q.FinishChecklist(ctx, store.FinishChecklistParams{ID: k.ID, By: pgInt8(ac.user.UserID), EntryID: pgInt8(entry)}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"entry_id": entry})
	}
}
