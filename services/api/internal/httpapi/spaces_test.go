package httpapi

import "testing"

func TestPlainSpaces(t *testing.T) {
	cases := map[string]string{
		"<p>This&nbsp;55-year-old&nbsp;Heathkit!</p>": "<p>This 55-year-old Heathkit!</p>",
		"TR&#160;123 and&#xA0;TR-606":                 "TR 123 and TR-606",
		"a b &NBSP; c":                                "a b   c",
		"R&amp;D, no spaces to fix":                   "R&amp;D, no spaces to fix",
	}
	for in, want := range cases {
		if got := plainSpaces(in); got != want {
			t.Errorf("plainSpaces(%q) = %q, want %q", in, got, want)
		}
	}
}
