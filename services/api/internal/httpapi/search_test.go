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
		"1N-4007":                 "((1n:* & 4007:*) | 1n4007:*)",
		"1N4007 diode":            "1n4007:* & diode:*",
		"5-12V":                   "5:* & 12v:*",
		"TR- -123 --":             "tr:* & 123:*",
		"a b c d e f g h-1-2":     "a:* & b:* & c:* & d:* & e:* & f:* & g:* & h:*",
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

func TestSearchMarks(t *testing.T) {
	for in, want := range map[string]string{
		"tube":     "tube:*",
		"1N4007":   "(1n4007:* | (1n & 4007:*))",
		"TR-123":   "((tr:* & 123:*) | tr123:*)",
		"B5X42A x": "(b5x42a:* | (b5x & 42a:*)) & x:*",
		"3478A":    "3478a:*",
		"Röhre12":  "(röhre12:* | (röhre & 12:*))",
	} {
		if got := searchMarks(in); got != want {
			t.Errorf("searchMarks(%q) = %q, want %q", in, got, want)
		}
	}
}
