package httpapi

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestFieldOf(t *testing.T) {
	e, v, both := []string{"electronics"}, []string{"vehicle"}, []string{"electronics", "vehicle"}
	for _, tc := range []struct {
		asked, kind string
		shop        []string
		want        string
		refused     bool
	}{
		{"", "device", e, "electronics", false},
		{"", "project", v, "vehicle", false},
		{"", "device", both, "", true}, // it must be said
		{"", "part", both, "", true},
		{"vehicle", "device", both, "vehicle", false},
		{"both", "device", both, "", true}, // a repair is one or the other
		{"both", "project", both, "", true},
		{"both", "tool", both, "both", false},
		{"both", "part", e, "electronics", false}, // nothing to share with
		{"vehicle", "device", e, "", true},        // not what this workshop does
		{"electronics", "tool", v, "", true},
		{"boats", "device", both, "", true},
	} {
		got, msg := fieldOf(tc.asked, tc.kind, tc.shop)
		if got != tc.want || (msg != "") != tc.refused {
			t.Errorf("fieldOf(%q, %q, %v) = %q, %q; want %q, refused %v", tc.asked, tc.kind, tc.shop, got, msg, tc.want, tc.refused)
		}
	}
}

func TestCleanFields(t *testing.T) {
	if got, msg := cleanFields([]string{"vehicle", "electronics", "vehicle"}); msg != "" || !slices.Equal(got, workFields) {
		t.Errorf("out of order and twice: %v, %q", got, msg)
	}
	for _, bad := range [][]string{{}, {"both"}, {"electronics", "boats"}} {
		if _, msg := cleanFields(bad); msg == "" {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestFieldRefused(t *testing.T) {
	if fieldRefused(&pgconn.PgError{Code: "23514", ConstraintName: "fields_go_together"}) == "" {
		t.Error("the database's refusal is not explained")
	}
	if fieldRefused(&pgconn.PgError{Code: "23514", ConstraintName: "quantity_in_range"}) != "" || fieldRefused(nil) != "" {
		t.Error("another error is taken for a refused field")
	}
}
