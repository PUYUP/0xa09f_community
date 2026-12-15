package httpapi

import (
	"regexp"
	"strings"
)

// nbsp matches the non-breaking space as an HTML entity (&nbsp;, &#160;,
// &#xa0;) or as the character itself.
var nbsp = regexp.MustCompile(`(?i)&nbsp;|&#160;|&#x0*a0;|\x{00a0}`)

// plainSpaces turns non-breaking spaces into ordinary ones. Text pasted into
// the rich editor (from Facebook, for one) arrives with &nbsp; between every
// word: the browser then keeps a whole paragraph on one line and can only
// break it at a hyphen ("TR-" / "123"), and the entity leaks into page
// titles. Nobody types a non-breaking space on purpose here.
func plainSpaces(s string) string {
	if !strings.ContainsAny(s, "& ") {
		return s
	}
	return nbsp.ReplaceAllString(s, " ")
}
