package httpapi

import (
	"strings"
	"unicode"
)

const (
	maxSearchLength = 200 // characters people may type
	maxSearchTerms  = 8
)

// searchQuery turns what someone typed ("Tube amp, Philips") into a
// PostgreSQL tsquery: every word must match, each as a prefix, so
// "tub amp" finds "Tube Amplifier". Only letters and digits survive, so
// nothing typed can be read as tsquery syntax. "" means "no search".
func searchQuery(typed string) string {
	if r := []rune(typed); len(r) > maxSearchLength {
		typed = string(r[:maxSearchLength])
	}
	words := strings.FieldsFunc(strings.ToLower(typed), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	terms := make([]string, 0, maxSearchTerms)
	for _, w := range words {
		if len(terms) == maxSearchTerms {
			break
		}
		terms = append(terms, w+":*")
	}
	return strings.Join(terms, " & ")
}
