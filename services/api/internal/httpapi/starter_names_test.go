package httpapi

import (
	"regexp"
	"testing"
)

func TestStarterNames(t *testing.T) {
	handle := regexp.MustCompile(`^user_[a-z0-9]{8}$`)
	name := regexp.MustCompile(`^[A-Z][a-z]+ [1-9]\d{2} Workshops$`)
	seen := map[string]bool{}
	for range 500 {
		h, n := randomHandle(), randomWorkshopName()
		if !handle.MatchString(h) || !handlePattern.MatchString(h) {
			t.Fatalf("bad handle %q", h)
		}
		if !name.MatchString(n) || len([]rune(n)) > 80 {
			t.Fatalf("bad workshop name %q", n)
		}
		seen[n] = true
	}
	if len(seen) < 300 { // 44 words x 900 numbers: names rarely repeat
		t.Errorf("only %d different names in 500", len(seen))
	}
}
