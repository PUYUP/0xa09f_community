package digest

import (
	"testing"
	"time"
)

func TestWeeklyIsMondaySevenUTC(t *testing.T) {
	cases := []struct{ from, want string }{
		{"2026-12-13T10:00:00Z", "2026-12-14T07:00:00Z"}, // Sunday -> Monday
		{"2026-12-14T06:59:00Z", "2026-12-14T07:00:00Z"}, // Monday before 7
		{"2026-12-14T07:00:00Z", "2026-12-21T07:00:00Z"}, // Monday at 7 -> next week
		{"2026-12-16T23:00:00Z", "2026-12-21T07:00:00Z"}, // Wednesday
	}
	for _, c := range cases {
		from, _ := time.Parse(time.RFC3339, c.from)
		got := weekly{}.Next(from).Format(time.RFC3339)
		if got != c.want {
			t.Errorf("Next(%s) = %s, want %s", c.from, got, c.want)
		}
	}
}

func TestQuote(t *testing.T) {
	if got := quote("  Hum   on\nFM  ", 40); got != "“Hum on FM”" {
		t.Errorf("quote = %q", got)
	}
	if got := quote("", 10); got != "(photos)" {
		t.Errorf("empty quote = %q", got)
	}
}
