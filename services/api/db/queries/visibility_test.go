// Package queries holds the SQL that sqlc turns into internal/store. This
// test keeps one promise of it: an item only for its workshop's people
// (assets.people_only) is in no list that visitors read.
package queries

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Queries that read items across workshops, or of one for visitors too, and
// say in another way who may look. Every entry says how.
var saysOtherwise = map[string]string{}

var (
	named    = regexp.MustCompile(`(?m)^-- name: (\w+) :\w+.*$`)
	comments = regexp.MustCompile(`(?m)--.*$`)
	items    = regexp.MustCompile(`\b(assets|asset_log_entries|contents|activities|help_requests)\b`)
	visitors = regexp.MustCompile(`visible_workshops\(|visibility\s*(=|IN|<>)`)
	hides    = regexp.MustCompile(`shown_to\(|people_only|visible_contents\(|can_see\(|feed_rows|@members|@viewer_is_member`)
)

func TestItemsForTheWorkshopsPeopleStayOutOfPublicLists(t *testing.T) {
	files, err := filepath.Glob("*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("no queries found", err)
	}
	seen := 0
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(raw)
		at := named.FindAllStringSubmatchIndex(src, -1)
		for i, m := range at {
			end := len(src)
			if i+1 < len(at) {
				end = at[i+1][0]
			}
			name, body := src[m[2]:m[3]], comments.ReplaceAllString(src[m[1]:end], "")
			if !items.MatchString(body) || !visitors.MatchString(body) {
				continue
			}
			seen++
			if hides.MatchString(body) {
				continue
			}
			if why := strings.TrimSpace(saysOtherwise[name]); why == "" {
				t.Errorf("%s: %s lists items visitors may see, but not whether they are only for the workshop's people: use shown_to(), visible_contents() or can_see(), or say in saysOtherwise why not", f, name)
			}
		}
	}
	if seen < 10 {
		t.Fatalf("only %d such queries found: does this test still look in the right place?", seen)
	}
}
