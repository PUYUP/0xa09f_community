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
// "tub amp" finds "Tube Amplifier". A code typed with a hyphen is also looked
// for without it ("1N-4007" finds "1N4007"); the other way round is in the
// index (search_words(), migration 00058). Only letters and digits survive,
// so nothing typed can be read as tsquery syntax. "" means "no search".
func searchQuery(typed string) string { return tsquery(typed, false) }

// searchMarks is what to mark in a snippet: the words of searchQuery, and for
// a code typed without its hyphen its two halves ("1N4007" marks "1N-4007").
func searchMarks(typed string) string { return tsquery(typed, true) }

func tsquery(typed string, marks bool) string {
	if r := []rune(typed); len(r) > maxSearchLength {
		typed = string(r[:maxSearchLength])
	}
	chunks := strings.FieldsFunc(strings.ToLower(typed), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	})
	terms, n := []string{}, 0
	for _, chunk := range chunks {
		words := strings.FieldsFunc(chunk, func(r rune) bool { return r == '-' })
		words = words[:min(len(words), maxSearchTerms-n)]
		if len(words) == 0 {
			continue
		}
		n += len(words)
		term := strings.Join(words, ":* & ") + ":*"
		if len(words) > 1 && strings.ContainsFunc(words[0], unicode.IsLetter) {
			term = "((" + term + ") | " + strings.Join(words, "") + ":*)"
		} else if w := words[0]; len(words) == 1 && marks && codeSplit(w) > 0 {
			term = "(" + term + " | (" + w[:codeSplit(w)] + " & " + w[codeSplit(w):] + ":*))"
		}
		terms = append(terms, term)
	}
	return strings.Join(terms, " & ")
}

// codeSplit is where a code's last number begins (2 in "1n4007"), 0 when no
// letter comes before a digit.
func codeSplit(w string) int {
	at, prev := 0, ' '
	for i, r := range w {
		if unicode.IsDigit(r) && unicode.IsLetter(prev) {
			at = i
		}
		prev = r
	}
	return at
}
