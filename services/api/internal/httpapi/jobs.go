package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

// Jobs inside a repair or project ("Power supply", "Brakes"): what there is to
// do, in order, each with its tasks, entries, parts, hours and cost. An item
// without jobs is one piece of work, as it always was.
//
// Whoever sees the item sees its jobs, tasks and (unless the workshop hides
// them, workshops.show_hours) hours; what a job costs and its budget are for
// the workshop's people (see costs.go).

const (
	maxJobs     = 60
	maxJobTasks = 60
	maxMinutes  = 60_000 // of one entry: a thousand hours
)

var jobStatuses = map[string]bool{"todo": true, "in_progress": true, "waiting": true, "done": true, "not_needed": true}

// hasJobs: what is worked on from a start to an end (not a tool's upkeep).
func hasJobs(kind string) bool { return hasStatus(kind) }

type jobTask struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type itemJob struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Note      string     `json:"note"`
	Status    string     `json:"status"`
	DoneAt    *time.Time `json:"done_at,omitempty"`
	Tasks     []jobTask  `json:"tasks"`
	Entries   int32      `json:"entries"`
	LastEntry int64      `json:"last_entry,omitempty"`
	Minutes   *int64     `json:"minutes,omitempty"` // absent: not shown to this viewer
	// Members only.
	Budget *money   `json:"budget,omitempty"`
	Cost   *costSum `json:"cost,omitempty"`
}

// entryJob is the job an entry is in, beside the entry.
type entryJob struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// seesHours: how long the work took, for its people, and for visitors where
// the workshop shows it.
func (ac assetCtx) seesHours() bool { return ac.canSeeOwner || (ac.w != nil && ac.w.ShowHours) }

// seesCosts: what an item cost, for the workshop's people (and whoever keeps
// it after the workshop is gone).
func (ac assetCtx) seesCosts() bool { return ac.canSeeOwner }

func (s *Server) itemJobs(ctx context.Context, ac assetCtx) ([]itemJob, error) {
	rows, err := s.q.ListItemJobs(ctx, ac.a.ID)
	if err != nil || len(rows) == 0 {
		return []itemJob{}, err
	}
	tasks, err := s.q.ListItemJobTasks(ctx, ac.a.ID)
	if err != nil {
		return nil, err
	}
	byJob := map[int64][]jobTask{}
	for _, t := range tasks {
		byJob[t.JobID] = append(byJob[t.JobID], jobTask{ID: t.ID, Text: t.Text, Done: t.DoneAt.Valid})
	}
	out := make([]itemJob, 0, len(rows))
	for _, r := range rows {
		j := itemJob{ID: r.ID, Name: r.Name, Note: r.Note, Status: r.Status, Tasks: byJob[r.ID], Entries: r.Entries, LastEntry: r.LastEntry}
		if j.Tasks == nil {
			j.Tasks = []jobTask{}
		}
		if r.DoneAt.Valid {
			j.DoneAt = &r.DoneAt.Time
		}
		if ac.seesHours() {
			minutes := r.Minutes
			j.Minutes = &minutes
		}
		if ac.seesCosts() {
			j.Budget = toMoney(r.Budget, r.Currency)
		}
		out = append(out, j)
	}
	return out, nil
}

// jobsDone is "3 of 7 jobs done": those not needed are left out.
func jobsDone(jobs []itemJob) (done, all int32) {
	for _, j := range jobs {
		if j.Status != "not_needed" {
			all++
		}
		if j.Status == "done" {
			done++
		}
	}
	return done, all
}

// withJobs adds an item's jobs, hours and (for its people) costs.
func (s *Server) withJobs(ctx context.Context, r *assetResponse, ac assetCtx) error {
	jobs, err := s.itemJobs(ctx, ac)
	if err != nil {
		return err
	}
	if ac.seesHours() {
		n, err := s.q.ItemMinutes(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		r.Minutes = &n
	}
	if ac.seesCosts() {
		if r.Costs, err = s.itemCosts(ctx, ac, jobs); err != nil {
			return err
		}
	}
	done, all := jobsDone(jobs)
	r.Jobs, r.JobsDone, r.JobsTotal = jobs, &done, &all
	return nil
}

// GET /v1/assets/:id/jobs
func (s *Server) listItemJobs(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok {
		return
	}
	jobs, err := s.itemJobs(c.Request.Context(), ac)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"jobs": jobs})
}

// ---- changing them ------------------------------------------------------------------------

// loadWork is loadAsset for a repair or project the caller can edit.
func (s *Server) loadWork(c *gin.Context) (assetCtx, bool) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return ac, false
	}
	if !hasJobs(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_jobs", "Only repairs and projects have jobs and costs.")
		return ac, false
	}
	return ac, true
}

// loadJob is loadWork and the job :job_id of it.
func (s *Server) loadJob(c *gin.Context) (assetCtx, store.ItemJob, bool) {
	ac, ok := s.loadWork(c)
	if !ok {
		return ac, store.ItemJob{}, false
	}
	j, ok := s.jobOf(c, ac, idParam(c, "job_id"))
	return ac, j, ok
}

// idParam reads a number from the address (0: not one).
func idParam(c *gin.Context, name string) int64 {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func (s *Server) jobOf(c *gin.Context, ac assetCtx, id int64) (store.ItemJob, bool) {
	j, err := s.q.GetItemJob(c.Request.Context(), store.GetItemJobParams{ID: id, AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusNotFound, "not_found", "That job is not on this item.")
		return j, false
	}
	if err != nil {
		internalError(c, err)
		return j, false
	}
	return j, true
}

// chosenJob is the job an entry, part or cost is for (0: none).
func (s *Server) chosenJob(c *gin.Context, ac assetCtx, id int64) (pgtype.Int8, bool) {
	if id == 0 {
		return pgtype.Int8{}, true
	}
	if !hasJobs(ac.a.Kind) {
		apiError(c, http.StatusBadRequest, "no_jobs", "Only repairs and projects have jobs.")
		return pgtype.Int8{}, false
	}
	_, err := s.q.GetItemJob(c.Request.Context(), store.GetItemJobParams{ID: id, AssetID: ac.a.ID})
	if isNotFound(err) {
		apiError(c, http.StatusBadRequest, "unknown_job", "Choose one of this item's jobs.")
		return pgtype.Int8{}, false
	}
	if err != nil {
		internalError(c, err)
		return pgtype.Int8{}, false
	}
	return pgInt8(id), true
}

type jobInput struct {
	Name     string   `json:"name"`
	Note     string   `json:"note"`
	Status   string   `json:"status"`
	Budget   *int64   `json:"budget"`   // hundredths; null: none
	Currency string   `json:"currency"` // of the budget; "": the workshop's
	Tasks    []string `json:"tasks"`    // when added
}

// oneLine is text for a name or a line: spaces tidied, at most max characters.
func oneLine(s string, max int) (string, bool) {
	s = strings.Join(strings.Fields(plainSpaces(s)), " ")
	return s, len([]rune(s)) <= max && !strings.ContainsRune(s, 0)
}

func (in *jobInput) clean() string {
	var ok bool
	if in.Name, ok = oneLine(in.Name, 120); !ok || in.Name == "" {
		return "Give the job a name, at most 120 characters."
	}
	in.Note = strings.TrimSpace(plainSpaces(strings.ReplaceAll(in.Note, "\r\n", "\n")))
	if in.Status == "" {
		in.Status = "todo"
	}
	switch {
	case len([]rune(in.Note)) > 2000 || strings.ContainsRune(in.Note, 0):
		return "The note can be at most 2000 characters."
	case !jobStatuses[in.Status]:
		return "Choose a status."
	case in.Budget != nil && (*in.Budget < 1 || *in.Budget > maxCost):
		return "A budget must be above 0."
	}
	tasks := make([]string, 0, len(in.Tasks))
	for _, t := range in.Tasks {
		if t, ok = oneLine(t, 200); !ok {
			return "A task can be at most 200 characters."
		}
		if t != "" {
			tasks = append(tasks, t)
		}
	}
	if in.Tasks = tasks; len(tasks) > maxJobTasks {
		return fmt.Sprintf("A job can have at most %d tasks.", maxJobTasks)
	}
	return ""
}

// addJobs adds jobs at the end of an item's list.
func (s *Server) addJobs(c *gin.Context, ac assetCtx, jobs []jobInput) ([]int64, bool) {
	ctx := c.Request.Context()
	var ids []int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time, for the limit
			return err
		}
		n, err := q.CountItemJobs(ctx, ac.a.ID)
		if err != nil {
			return err
		}
		if int(n)+len(jobs) > maxJobs {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("An item can have at most %d jobs.", maxJobs))
			return errHandled{}
		}
		for _, in := range jobs {
			budget, cur, err := budgetValues(ctx, c, q, ac, in.Budget, in.Currency)
			if err != nil {
				return err
			}
			j, err := q.AddItemJob(ctx, store.AddItemJobParams{AssetID: ac.a.ID, Name: in.Name, Note: in.Note, Status: in.Status,
				Budget: budget, Currency: cur, CreatedBy: pgInt8(ac.user.UserID)})
			if err != nil {
				return err
			}
			for _, t := range in.Tasks {
				if _, err := q.AddJobTask(ctx, store.AddJobTaskParams{JobID: j.ID, Text: t}); err != nil {
					return err
				}
			}
			ids = append(ids, j.ID)
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	return ids, answered(c, err)
}

// answered: the transaction went well. If not, the caller has been told.
func answered(c *gin.Context, err error) bool {
	if _, handled := err.(errHandled); handled {
		return false
	}
	if err != nil {
		internalError(c, err)
		return false
	}
	return true
}

// POST /v1/assets/:id/jobs {"name", "note", "status", "budget", "currency", "tasks"}
func (s *Server) addItemJob(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	var in jobInput
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	if ids, ok := s.addJobs(c, ac, []jobInput{in}); ok {
		c.JSON(http.StatusCreated, gin.H{"id": ids[0]})
	}
}

// PATCH /v1/assets/:id/jobs/:job_id: what is sent changes ("budget": null: none).
func (s *Server) updateItemJob(c *gin.Context) {
	ac, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	in := jobInput{Name: j.Name, Note: j.Note, Status: j.Status, Currency: j.Currency.String}
	if j.Budget.Valid {
		was := j.Budget.Int64
		in.Budget = &was
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	in.Tasks = nil
	if msg := in.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		budget, cur, err := budgetValues(ctx, c, q, ac, in.Budget, in.Currency)
		if err != nil {
			return err
		}
		if _, err := q.SetItemJob(ctx, store.SetItemJobParams{ID: j.ID, AssetID: ac.a.ID, Name: in.Name, Note: in.Note, Status: in.Status, Budget: budget, Currency: cur}); err != nil {
			return err
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// DELETE /v1/assets/:id/jobs/:job_id: its entries and costs stay with the item.
func (s *Server) deleteItemJob(c *gin.Context) {
	ac, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	if _, err := s.q.DeleteItemJob(c.Request.Context(), store.DeleteItemJobParams{ID: j.ID, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// order reads {"ids": [...]}: all of them in the new order, each once.
func order(c *gin.Context, have []int64) ([]int64, bool) {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return nil, false
	}
	want, sent := slices.Sorted(slices.Values(have)), slices.Sorted(slices.Values(in.IDs))
	if !slices.Equal(want, sent) {
		apiError(c, http.StatusConflict, "changed", "The list changed meanwhile. Reload the page and try again.")
		return nil, false
	}
	return in.IDs, true
}

// PUT /v1/assets/:id/jobs/order {"ids"}
func (s *Server) setItemJobOrder(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := s.q.ListItemJobs(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	have := make([]int64, 0, len(rows))
	for _, r := range rows {
		have = append(have, r.ID)
	}
	ids, ok := order(c, have)
	if !ok {
		return
	}
	if err := s.q.SetItemJobOrder(ctx, store.SetItemJobOrderParams{Ids: ids, AssetID: ac.a.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- tasks --------------------------------------------------------------------------------

// POST /v1/assets/:id/jobs/:job_id/tasks {"text"}: one task, or one per line.
func (s *Server) addJobTasks(c *gin.Context) {
	ac, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	lines := jobInput{Name: j.Name, Tasks: strings.Split(in.Text, "\n")}
	if msg := lines.clean(); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	if len(lines.Tasks) == 0 {
		apiError(c, http.StatusBadRequest, "invalid", "Write what there is to do.")
		return
	}
	ctx := c.Request.Context()
	var ids []int64
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.GetAssetForUpdate(ctx, ac.a.ID); err != nil { // one at a time, for the limit
			return err
		}
		n, err := q.CountJobTasks(ctx, j.ID)
		if err != nil {
			return err
		}
		if int(n)+len(lines.Tasks) > maxJobTasks {
			apiError(c, http.StatusBadRequest, "too_many", fmt.Sprintf("A job can have at most %d tasks.", maxJobTasks))
			return errHandled{}
		}
		for _, t := range lines.Tasks {
			added, err := q.AddJobTask(ctx, store.AddJobTaskParams{JobID: j.ID, Text: t})
			if err != nil {
				return err
			}
			ids = append(ids, added.ID)
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.JSON(http.StatusCreated, gin.H{"ids": ids})
	}
}

// PATCH /v1/assets/:id/jobs/:job_id/tasks/:task_id {"text", "done"}, either or
// both. The first task ticked off starts the job.
func (s *Server) updateJobTask(c *gin.Context) {
	ac, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	var in struct {
		Text *string `json:"text"`
		Done *bool   `json:"done"`
	}
	if c.ShouldBindJSON(&in) != nil || (in.Text == nil && in.Done == nil) {
		apiError(c, http.StatusBadRequest, "invalid_json", "Say what changes: the text, or whether it is done.")
		return
	}
	set := store.SetJobTaskParams{ID: idParam(c, "task_id"), JobID: j.ID, By: ac.user.UserID}
	if in.Text != nil {
		if set.Text, ok = oneLine(*in.Text, 200); !ok || set.Text == "" {
			apiError(c, http.StatusBadRequest, "invalid", "Write what there is to do, at most 200 characters.")
			return
		}
	}
	if in.Done != nil {
		set.Done = pgtype.Bool{Bool: *in.Done, Valid: true}
	}
	ctx := c.Request.Context()
	err := s.inTx(ctx, func(_ pgx.Tx, q *store.Queries) error {
		if _, err := q.SetJobTask(ctx, set); isNotFound(err) {
			apiError(c, http.StatusNotFound, "not_found", "That task is no longer on the job.")
			return errHandled{}
		} else if err != nil {
			return err
		}
		if set.Done.Bool {
			if err := q.StartItemJob(ctx, j.ID); err != nil {
				return err
			}
		}
		return q.TouchAsset(ctx, ac.a.ID)
	})
	if answered(c, err) {
		c.Status(http.StatusNoContent)
	}
}

// DELETE /v1/assets/:id/jobs/:job_id/tasks/:task_id
func (s *Server) deleteJobTask(c *gin.Context) {
	_, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	n, err := s.q.DeleteJobTask(c.Request.Context(), store.DeleteJobTaskParams{ID: idParam(c, "task_id"), JobID: j.ID})
	if err != nil {
		internalError(c, err)
		return
	}
	if n == 0 {
		apiError(c, http.StatusNotFound, "not_found", "That task is no longer on the job.")
		return
	}
	c.Status(http.StatusNoContent)
}

// PUT /v1/assets/:id/jobs/:job_id/tasks/order {"ids"}
func (s *Server) setJobTaskOrder(c *gin.Context) {
	ac, j, ok := s.loadJob(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	rows, err := s.q.ListItemJobTasks(ctx, ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	var have []int64
	for _, r := range rows {
		if r.JobID == j.ID {
			have = append(have, r.ID)
		}
	}
	ids, ok := order(c, have)
	if !ok {
		return
	}
	if err := s.q.SetJobTaskOrder(ctx, store.SetJobTaskOrderParams{Ids: ids, JobID: j.ID}); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- lists to start from ------------------------------------------------------------------

// GET /v1/job-templates?field=&kind=: ready lists of jobs for that field of
// work and kind of item.
func (s *Server) listJobTemplates(c *gin.Context) {
	field, ok := fieldFilter(c)
	if !ok {
		return
	}
	kind, vehicle := c.Query("kind"), c.Query("vehicle")
	out := []jobTemplate{}
	for _, t := range jobTemplates {
		if (field == "" || t.Field == field) && (kind == "" || slices.Contains(t.Kinds, kind)) && (vehicle == "" || madeFor(t.Vehicles, store.Asset{VehicleType: optText(&vehicle)})) {
			out = append(out, t)
		}
	}
	c.JSON(http.StatusOK, gin.H{"templates": out})
}

// POST /v1/assets/:id/jobs/template {"template", "jobs": [0, 2]}: the chosen
// jobs of a list (absent: all), with their tasks. Jobs the item has already
// (by name) are left alone.
func (s *Server) addJobsFromTemplate(c *gin.Context) {
	ac, ok := s.loadWork(c)
	if !ok {
		return
	}
	var in struct {
		Template string `json:"template"`
		Jobs     *[]int `json:"jobs"`
	}
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	i := slices.IndexFunc(jobTemplates, func(t jobTemplate) bool { return t.ID == in.Template && t.fits(ac.a) })
	if i < 0 {
		apiError(c, http.StatusBadRequest, "unknown_template", "Choose a list for this kind of item.")
		return
	}
	rows, err := s.q.ListItemJobs(c.Request.Context(), ac.a.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	has := map[string]bool{}
	for _, r := range rows {
		has[strings.ToLower(r.Name)] = true
	}
	var jobs []jobInput
	for n, j := range jobTemplates[i].Jobs {
		if (in.Jobs == nil || slices.Contains(*in.Jobs, n)) && !has[strings.ToLower(j.Name)] {
			jobs = append(jobs, jobInput{Name: j.Name, Status: "todo", Tasks: j.Tasks})
		}
	}
	if len(jobs) == 0 {
		apiError(c, http.StatusBadRequest, "nothing_new", "Choose at least one job that is not on this item yet.")
		return
	}
	if ids, ok := s.addJobs(c, ac, jobs); ok {
		c.JSON(http.StatusCreated, gin.H{"ids": ids})
	}
}

// ---- entries ------------------------------------------------------------------------------

// entryWork is the job an entry was for, whether it finished it, and how long
// it took.
type entryWork struct {
	job      pgtype.Int8
	finished bool
	minutes  pgtype.Int4
}

// workOf checks an entry's job and minutes (0: none, not said).
func (s *Server) workOf(c *gin.Context, ac assetCtx, job int64, finished bool, minutes int32) (entryWork, bool) {
	w := entryWork{}
	if minutes < 0 || minutes > maxMinutes {
		apiError(c, http.StatusBadRequest, "invalid", fmt.Sprintf("An entry can take at most %d hours.", maxMinutes/60))
		return w, false
	}
	var ok bool
	if w.job, ok = s.chosenJob(c, ac, job); !ok {
		return w, false
	}
	w.finished = finished && w.job.Valid
	w.minutes = pgtype.Int4{Int32: minutes, Valid: minutes > 0}
	return w, true
}

// followJobs moves the jobs an entry was and is for: one worked on has
// started, one it finished is done since that day, and one that no entry
// finishes any more is open again.
func followJobs(ctx context.Context, q *store.Queries, was, is entryWork, worked time.Time) error {
	if was.finished && (was.job != is.job || !is.finished) {
		if err := q.ReopenItemJob(ctx, was.job.Int64); err != nil {
			return err
		}
	}
	switch {
	case !is.job.Valid:
		return nil
	case is.finished:
		return q.FinishItemJob(ctx, store.FinishItemJobParams{ID: is.job.Int64, DoneAt: worked})
	case is.job != was.job:
		return q.StartItemJob(ctx, is.job.Int64)
	}
	return nil
}
