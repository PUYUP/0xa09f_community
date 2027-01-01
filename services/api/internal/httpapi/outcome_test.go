package httpapi

import (
	"testing"
	"time"
)

func TestWorkedAt(t *testing.T) {
	now := time.Date(2027, 1, 1, 20, 30, 0, 0, time.UTC) // already 2 January in Jakarta
	for _, tc := range []struct {
		day, tz, want string
		refused       bool
	}{
		{"", "", "2027-01-01T20:30:00Z", false},
		{"2027-01-02", "Asia/Jakarta", "2027-01-01T20:30:00Z", false}, // today there
		{"2027-01-02", "UTC", "", true},                               // tomorrow here
		{"2019-04-27", "Asia/Jakarta", "2019-04-27T05:00:00Z", false}, // noon there
		{"2019-04-27", "Nowhere/Else", "2019-04-27T12:00:00Z", false},
		{"27/04/2019", "UTC", "", true},
		{"1066-10-14", "UTC", "", true},
	} {
		got, msg := workedAt(tc.day, tc.tz, now)
		if (msg != "") != tc.refused || (!tc.refused && got.UTC().Format(time.RFC3339) != tc.want) {
			t.Errorf("workedAt(%q, %q) = %v, %q; want %s, refused %v", tc.day, tc.tz, got.UTC(), msg, tc.want, tc.refused)
		}
	}
}

func TestRepairSummary(t *testing.T) {
	for _, tc := range []struct {
		in      repairSummary
		status  string
		refused bool
		reason  string
	}{
		{repairSummary{Outcome: "fixed", Reason: "left over"}, "done", false, ""},
		{repairSummary{Outcome: "not_repairable", Reason: " No spare flyback. "}, "done", false, "No spare flyback."},
		{repairSummary{Outcome: "fixed"}, "testing", true, ""}, // it has not ended
		{repairSummary{Outcome: "exploded"}, "done", true, ""},
		{repairSummary{Symptom: "No sound"}, "received", false, ""}, // the lines can come first
	} {
		msg := tc.in.clean(tc.status)
		if (msg != "") != tc.refused || (!tc.refused && tc.in.Reason != tc.reason) {
			t.Errorf("%+v at %s: %q", tc.in, tc.status, msg)
		}
	}
}
