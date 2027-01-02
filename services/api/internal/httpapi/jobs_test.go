package httpapi

import (
	"slices"
	"strings"
	"testing"
	"time"

	"a09f/api/internal/store"
)

// Every ready list is for one field and one kind of work, and its jobs could
// be typed by hand: the same limits hold.
func TestJobTemplatesAreValid(t *testing.T) {
	seen := map[string]bool{}
	for _, tpl := range jobTemplates {
		if seen[tpl.ID] || tpl.ID == "" {
			t.Errorf("%q is there twice, or has no id", tpl.ID)
		}
		seen[tpl.ID] = true
		if !slices.Contains(workFields, tpl.Field) || len(tpl.Kinds) == 0 || slices.ContainsFunc(tpl.Kinds, func(k string) bool { return !hasJobs(k) }) {
			t.Errorf("%s: for field %q and kinds %q", tpl.ID, tpl.Field, tpl.Kinds)
		}
		if tpl.Name == "" || tpl.Description == "" || len(tpl.Jobs) == 0 || len(tpl.Jobs) > maxJobs {
			t.Errorf("%s: needs a name, a description and 1 to %d jobs", tpl.ID, maxJobs)
		}
		names := map[string]bool{}
		for _, j := range tpl.Jobs {
			in := jobInput{Name: j.Name, Tasks: slices.Clone(j.Tasks)}
			if msg := in.clean(); msg != "" {
				t.Errorf("%s: %s: %s", tpl.ID, j.Name, msg)
			}
			if len(in.Tasks) != len(j.Tasks) || in.Name != j.Name || len(j.Tasks) == 0 {
				t.Errorf("%s: %s: no tasks, or empty or untidy text", tpl.ID, j.Name)
			}
			if names[strings.ToLower(j.Name)] {
				t.Errorf("%s: %s is there twice", tpl.ID, j.Name)
			}
			names[strings.ToLower(j.Name)] = true
		}
	}
}

func TestJobInput(t *testing.T) {
	budget := int64(0)
	for _, c := range []struct {
		name string
		in   jobInput
		ok   bool
	}{
		{"plain", jobInput{Name: " Power   supply "}, true},
		{"no name", jobInput{Name: "  "}, false},
		{"long name", jobInput{Name: strings.Repeat("x", 121)}, false},
		{"unknown status", jobInput{Name: "x", Status: "paused"}, false},
		{"no budget of nothing", jobInput{Name: "x", Budget: &budget}, false},
		{"long task", jobInput{Name: "x", Tasks: []string{strings.Repeat("x", 201)}}, false},
		{"too many tasks", jobInput{Name: "x", Tasks: slices.Repeat([]string{"x"}, maxJobTasks+1)}, false},
	} {
		if msg := c.in.clean(); (msg == "") != c.ok {
			t.Errorf("%s: %q", c.name, msg)
		}
	}
	in := jobInput{Name: " Power   supply ", Tasks: []string{"", " Measure  the rails ", "\t"}}
	in.clean()
	if in.Name != "Power supply" || in.Status != "todo" || !slices.Equal(in.Tasks, []string{"Measure the rails"}) {
		t.Errorf("not tidied: %+v", in)
	}
}

func TestJobsDoneLeavesOutWhatIsNotNeeded(t *testing.T) {
	jobs := []itemJob{{Status: "done"}, {Status: "not_needed"}, {Status: "waiting"}, {Status: "done"}, {Status: "todo"}}
	if done, all := jobsDone(jobs); done != 2 || all != 4 {
		t.Errorf("%d of %d, want 2 of 4", done, all)
	}
}

func TestCostInput(t *testing.T) {
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	some, less := int64(12_50), int64(-1)
	good := costInput{Kind: "outside_work", Description: " Chrome  plating ", PaidOn: "2026-12-20", Amount: &some}
	if msg := good.clean(now); msg != "" || good.Description != "Chrome plating" {
		t.Errorf("%q, %+v", msg, good)
	}
	for name, in := range map[string]costInput{
		"worked out, never typed": {Kind: "stock", Description: "x", PaidOn: "2026-12-20", Amount: &some},
		"no description":          {Kind: "other", PaidOn: "2026-12-20", Amount: &some},
		"no amount":               {Kind: "other", Description: "x", PaidOn: "2026-12-20"},
		"below zero":              {Kind: "other", Description: "x", PaidOn: "2026-12-20", Amount: &less},
		"no day":                  {Kind: "other", Description: "x", Amount: &some},
		"still to come":           {Kind: "other", Description: "x", PaidOn: "2027-02-01", Amount: &some},
	} {
		if in.clean(now) == "" {
			t.Errorf("%s: taken", name)
		}
	}
	for k := range ownCostKinds {
		if !slices.Contains(costKinds, k) {
			t.Errorf("%s is never added up", k)
		}
	}
}

// The totals are the money spent: per currency, money back taken off, and
// parts without a price counted apart.
func TestCostsAddUp(t *testing.T) {
	s := costSum{}
	for _, r := range []store.ItemCostTotalsRow{
		{Kind: "stock", Currency: "IDR", Amount: 150_000_00}, {Kind: "stock", Currency: "", Parts: 2}, {Kind: "outside_work", Currency: "IDR", Amount: 400_000_00},
		{Kind: "shipping", Currency: "USD", Amount: 18_50}, {Kind: "money_back", Currency: "IDR", Amount: -50_000_00},
	} {
		s.put(r)
	}
	want := []money{{500_000_00, "IDR"}, {18_50, "USD"}}
	if !slices.Equal(s.Totals, want) || s.Unpriced != 2 {
		t.Errorf("%+v, want %+v and 2 without a price", s, want)
	}
}
