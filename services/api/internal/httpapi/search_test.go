package httpapi

import (
	"strings"
	"testing"
)

func TestSearchQuery(t *testing.T) {
	cases := map[string]string{
		"":                        "",
		"   ":                     "",
		"Tube":                    "tube:*",
		"tub amp":                 "tub:* & amp:*",
		"Tube amp, Philips!":      "tube:* & amp:* & philips:*",
		"Grundig's 1957":          "grundig:* & s:* & 1957:*",
		"a & b | !c <-> d:* ' \\": "a:* & b:* & c:* & d:*",
		"Röhrenradio":             "röhrenradio:*",
		"真空管":                     "真空管:*",
		"one two three four five six seven eight nine": "one:* & two:* & three:* & four:* & five:* & six:* & seven:* & eight:*",
	}
	for in, want := range cases {
		if got := searchQuery(in); got != want {
			t.Errorf("searchQuery(%q) = %q, want %q", in, got, want)
		}
	}
	if got := searchQuery(strings.Repeat("x", 500)); len(got) != maxSearchLength+2 {
		t.Errorf("long input not cut: %d characters", len(got))
	}
}
