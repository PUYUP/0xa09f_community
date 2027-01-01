package migrations

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Community content rule (see /terms, section "Workshops and your content"):
//
//	Deleting a workshop must never delete the content made in it. Content
//	tables reference workshops with ON DELETE SET NULL, so the content stays
//	on a09f, no longer attached to any workshop.
//
// Only the workshop's own bookkeeping may disappear with it.
var mayCascadeWithWorkshop = map[string]bool{
	"workshop_members":        true, // who is in the workshop
	"workshop_invitations":    true, // pending invitations to it
	"workshop_slug_history":   true, // the handles it gave up (they point at it)
	"workshop_services":       true, // what it offers (its own listing)
	"receipts":                true, // what it bought (the parts stay, and keep what they cost)
	"invoices":                true, // what it billed its customers
	"estimates":               true, // what it told them it was going to cost
	"follows":                 true, // who follows it (the rest of their follows stay)
	"workshop_message_blocks": true, // who it takes no questions from, or who refuses its messages
}

var (
	createTable = regexp.MustCompile(`(?is)CREATE TABLE\s+(?:IF NOT EXISTS\s+)?(\w+)\s*\((.*?)\n\);`)
	alterTable  = regexp.MustCompile(`(?is)ALTER TABLE\s+(\w+)\s+(.*?);`)
	refWorkshop = regexp.MustCompile(`(?is)REFERENCES\s+workshops\s*\(\s*id\s*\)([^,\n]*)`)
)

func TestDeletingAWorkshopNeverDeletesContent(t *testing.T) {
	files, err := fs.Glob(FS, "*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	checked := 0
	for _, f := range files {
		raw, _ := fs.ReadFile(FS, f)
		up := string(raw)
		if i := strings.Index(up, "-- +goose Down"); i >= 0 {
			up = up[:i]
		}
		check := func(table, body string) {
			for _, m := range refWorkshop.FindAllStringSubmatch(body, -1) {
				checked++
				onDelete := strings.ToUpper(strings.Join(strings.Fields(m[1]), " "))
				switch {
				case mayCascadeWithWorkshop[table]:
					// bookkeeping: anything goes
				case !strings.Contains(onDelete, "ON DELETE SET NULL"):
					t.Errorf("%s: table %q references workshops without ON DELETE SET NULL (%q).\n"+
						"Content must survive a deleted workshop; see the rule in rules_test.go.", f, table, strings.TrimSpace(m[1]))
				}
			}
		}
		for _, m := range createTable.FindAllStringSubmatch(up, -1) {
			check(m[1], m[2])
		}
		for _, m := range alterTable.FindAllStringSubmatch(up, -1) {
			check(m[1], m[2])
		}
	}
	if checked < len(mayCascadeWithWorkshop) {
		t.Fatalf("found only %d references to workshops; the parser is probably broken", checked)
	}
}

// The checker must actually catch a bad migration.
func TestRuleCatchesCascade(t *testing.T) {
	bad := "CREATE TABLE assets (\n    id BIGSERIAL PRIMARY KEY,\n    workshop_id BIGINT REFERENCES workshops (id) ON DELETE CASCADE\n);"
	m := createTable.FindStringSubmatch(bad)
	if m == nil || m[1] != "assets" {
		t.Fatal("CREATE TABLE not parsed")
	}
	ref := refWorkshop.FindStringSubmatch(m[2])
	if ref == nil || strings.Contains(strings.ToUpper(ref[1]), "SET NULL") {
		t.Fatal("a cascading content table would slip through")
	}
	good := "workshop_id BIGINT REFERENCES workshops (id) ON DELETE SET NULL,"
	if ref := refWorkshop.FindStringSubmatch(good); ref == nil || !strings.Contains(strings.ToUpper(ref[1]), "ON DELETE SET NULL") {
		t.Fatal("a correct content table would be rejected")
	}
}
