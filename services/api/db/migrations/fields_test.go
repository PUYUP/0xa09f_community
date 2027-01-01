package migrations

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// Electronics and vehicles are kept apart (00060_fields.sql): every table that
// hangs on an item carries the item's mark, tied to it by a foreign key on
// (asset_id, field), so a record cannot be of another field than its item. A
// new table that forgets it fails here.
//
// References that only name a part or tool used on an item are covered by the
// fields_go_together trigger instead; the same table carries the item's mark.

var (
	dropTable   = regexp.MustCompile(`(?i)DROP TABLE\s+(?:IF EXISTS\s+)?(\w+)`)
	dropColumn  = regexp.MustCompile(`(?i)DROP COLUMN\s+(?:IF EXISTS\s+)?(\w+)`)
	refItem     = regexp.MustCompile(`(?i)REFERENCES\s+assets\s*\(\s*id\s*\)`)
	refMarked   = regexp.MustCompile(`(?i)FOREIGN KEY\s*\(\s*asset_id\s*,\s*field\s*\)\s*REFERENCES\s+assets\s*\(\s*id\s*,\s*field\s*\)`)
	markTrigger = regexp.MustCompile(`(?is)CREATE TRIGGER\s+field_from_item\s+BEFORE INSERT OR UPDATE OF asset_id ON\s+(\w+)`)
)

// unmarked returns the tables that hang on an item without carrying its mark.
func unmarked(ups []string) map[string]string {
	hangs, marked, filled := map[string]bool{}, map[string]bool{}, map[string]bool{}
	see := func(table, body string) {
		if refItem.MatchString(body) {
			hangs[table] = true
		}
		if refMarked.MatchString(body) {
			hangs[table], marked[table] = true, true
		}
		for _, m := range dropColumn.FindAllStringSubmatch(body, -1) {
			if m[1] == "asset_id" { // no longer hangs on an item (comments, 00040)
				delete(hangs, table)
			}
		}
	}
	for _, up := range ups {
		for _, m := range createTable.FindAllStringSubmatch(up, -1) {
			see(m[1], m[2])
		}
		for _, m := range alterTable.FindAllStringSubmatch(up, -1) {
			see(m[1], m[2])
		}
		for _, m := range markTrigger.FindAllStringSubmatch(up, -1) {
			filled[m[1]] = true
		}
		for _, m := range dropTable.FindAllStringSubmatch(up, -1) {
			delete(hangs, m[1])
		}
	}
	out := map[string]string{}
	for t := range hangs {
		switch {
		case !marked[t]:
			out[t] = "has no FOREIGN KEY (asset_id, field) REFERENCES assets (id, field)"
		case !filled[t]:
			out[t] = "has no field_from_item trigger"
		}
	}
	return out
}

func TestWhatHangsOnAnItemCarriesItsField(t *testing.T) {
	files, err := fs.Glob(FS, "*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found: %v", err)
	}
	ups := []string{}
	marks := 0
	for _, f := range files {
		raw, _ := fs.ReadFile(FS, f)
		up, _, _ := strings.Cut(string(raw), "-- +goose Down")
		marks += len(refMarked.FindAllString(up, -1))
		ups = append(ups, up)
	}
	if marks < 9 {
		t.Fatalf("found only %d marked references to items; the parser is probably broken", marks)
	}
	for table, why := range unmarked(ups) {
		t.Errorf("table %q hangs on an item but %s.\nElectronics and vehicles are kept apart; see the rule in fields_test.go.", table, why)
	}
}

// The checker must actually catch a table that forgets the mark.
func TestRuleCatchesUnmarkedTable(t *testing.T) {
	bad := "CREATE TABLE asset_jobs (\n    id BIGSERIAL PRIMARY KEY,\n    asset_id BIGINT NOT NULL REFERENCES assets (id) ON DELETE CASCADE\n);"
	if why := unmarked([]string{bad})["asset_jobs"]; why == "" {
		t.Fatal("a table without the mark would slip through")
	}
	half := "CREATE TABLE asset_jobs (\n    id BIGSERIAL PRIMARY KEY,\n    asset_id BIGINT NOT NULL,\n    field TEXT NOT NULL,\n    FOREIGN KEY (asset_id, field) REFERENCES assets (id, field) ON UPDATE CASCADE ON DELETE CASCADE\n);"
	if why := unmarked([]string{half})["asset_jobs"]; why == "" {
		t.Fatal("a mark nobody fills in would slip through")
	}
	good := half + "\nCREATE TRIGGER field_from_item BEFORE INSERT OR UPDATE OF asset_id ON asset_jobs FOR EACH ROW EXECUTE FUNCTION field_from_item();"
	if len(unmarked([]string{good})) != 0 {
		t.Fatal("a correct table would be rejected")
	}
}
