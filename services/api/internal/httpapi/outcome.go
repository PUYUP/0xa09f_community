package httpapi

// How a repair ended. "Done" says the work is over; the outcome says whether
// it worked: fixed, partly fixed, not repairable or returned unrepaired, with
// why. A repair that is done without one reads "Outcome not recorded": it is
// never guessed, and only a repair recorded as fixed counts as fixed (model
// pages, profiles, the weekly email).
//
// Beside it, the repair in three lines for whoever has the same fault:
// symptom, cause and fix. They can be written at any time.

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"a09f/api/internal/store"
)

var outcomes = map[string]bool{"fixed": true, "partly_fixed": true, "not_repairable": true, "returned_unrepaired": true}

const maxSummaryLine = 1000

// repairSummary is the outcome and the three lines, as sent and as shown.
type repairSummary struct {
	Outcome string `json:"outcome"` // "": not recorded
	Reason  string `json:"reason"`
	Symptom string `json:"symptom"`
	Cause   string `json:"cause"`
	Fix     string `json:"fix"`
}

func (in *repairSummary) clean(status string) string {
	for _, f := range []struct {
		v    *string
		name string
	}{{&in.Reason, "why"}, {&in.Symptom, "symptom"}, {&in.Cause, "cause"}, {&in.Fix, "fix"}} {
		*f.v = strings.TrimSpace(plainSpaces(strings.ReplaceAll(*f.v, "\r\n", "\n")))
		if strings.ContainsRune(*f.v, 0) {
			return "The text contains characters that cannot be stored."
		}
		if len([]rune(*f.v)) > maxSummaryLine {
			return "The " + f.name + " can be at most 1000 characters."
		}
	}
	switch {
	case in.Outcome != "" && !outcomes[in.Outcome]:
		return "Choose how it ended."
	case in.Outcome != "" && status != "done":
		return "Set the status to Done first: an outcome is for a repair that has ended."
	case in.Outcome == "fixed" || in.Outcome == "":
		in.Reason = "" // why it was not fixed
	}
	return ""
}

func summaryOf(a store.Asset) repairSummary {
	return repairSummary{Outcome: a.Outcome.String, Reason: a.OutcomeReason, Symptom: a.Symptom, Cause: a.Cause, Fix: a.Fix}
}

func (r repairSummary) params(id int64) store.SetOutcomeParams {
	p := store.SetOutcomeParams{ID: id, OutcomeReason: r.Reason, Symptom: r.Symptom, Cause: r.Cause, Fix: r.Fix}
	if r.Outcome != "" {
		p.Outcome = optText(&r.Outcome)
	}
	return p
}

// PUT /v1/assets/:id/outcome {outcome, reason, symptom, cause, fix}; what is
// left out stays as it is.
func (s *Server) setOutcome(c *gin.Context) {
	ac, ok := s.loadAsset(c)
	if !ok || !requireAssetEdit(c, ac) {
		return
	}
	if ac.a.Kind != "device" {
		apiError(c, http.StatusBadRequest, "invalid", "Only repairs have an outcome.")
		return
	}
	in := summaryOf(ac.a)
	if c.ShouldBindJSON(&in) != nil {
		apiError(c, http.StatusBadRequest, "invalid_json", "The request body is not valid JSON.")
		return
	}
	if msg := in.clean(ac.a.Status.String); msg != "" {
		apiError(c, http.StatusBadRequest, "invalid", msg)
		return
	}
	a, err := s.q.SetOutcome(c.Request.Context(), in.params(ac.a.ID))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, summaryOf(a))
}

// ---- when the work was done ------------------------------------------------------------

const maxEntryTitle = 120

// cleanEntryTitle tidies an entry's optional title.
func cleanEntryTitle(t string) (string, string) {
	t = strings.Join(strings.Fields(plainSpaces(t)), " ")
	if len([]rune(t)) > maxEntryTitle || strings.ContainsRune(t, 0) {
		return "", "A title can be at most 120 characters."
	}
	return t, ""
}

// workedAt is the moment for work done on a day ("2019-04-27") as the writer's
// clock has it (tz: an IANA zone): now when that day is today, else noon, so
// the day reads the same wherever it is looked at. "" is today.
func workedAt(day, tz string, now time.Time) (time.Time, string) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	today := now.In(loc).Format(time.DateOnly)
	if day == "" || day == today {
		return now, ""
	}
	d, err := time.ParseInLocation(time.DateOnly, day, loc)
	switch {
	case err != nil:
		return now, "Choose the date of the work."
	case day > today:
		return now, "The date of the work cannot be in the future."
	case d.Year() < 1900:
		return now, "The date of the work is too long ago."
	}
	return d.Add(12 * time.Hour), ""
}
