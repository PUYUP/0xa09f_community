package httpapi

import (
	"strings"
	"unicode"
)

const (
	maxSearchLength = 200 // characters people may type
	maxSearchTerms  = 8
)

// stopWords are the words PostgreSQL's English search leaves out (its
// english.stop). A code cannot be looked for by its halves when the first is
// one of them: IN14, a tube, would find "in 14 days".
var stopWords = func() map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(`
		i me my myself we our ours ourselves you your yours yourself yourselves he
		him his himself she her hers herself it its itself they them their theirs
		themselves what which who whom this that these those am is are was were be
		been being have has had having do does did doing a an the and but if or
		because as until while of at by for with about against between into through
		during before after above below to from up down in out on off over under
		again further then once here there when where why how all any both each few
		more most other some such no nor not only own same so than too very s t can
		will just don should now
	`) {
		set[w] = true
	}
	return set
}()

// searchQuery turns what someone typed ("Tube amp, Philips") into a
// PostgreSQL tsquery: every word must match, each as a prefix, so
// "tub amp" finds "Tube Amplifier". Codes are found however they are written:
// AU717, AU-717 and AU 717 find each other, and so do ACDC and AC/DC (the
// index has them joined too: search_words(), migration 00059). Only letters
// and digits survive, so nothing typed can be read as tsquery syntax. ""
// means "no search".
func searchQuery(typed string) string { return tsquery(typed, false) }

// searchMarks is what to mark in a snippet: the words of searchQuery, and the
// halves of a code wherever they are ("IN14" marks the 14 of "IN-14").
func searchMarks(typed string) string { return tsquery(typed, true) }

func tsquery(typed string, marks bool) string {
	terms := []string{}
	for _, words := range searchTerms(typed) {
		term := strings.Join(words, ":* & ") + ":*"
		if len(words) > 1 {
			term = "((" + term + ") | " + strings.Join(words, "") + ":*)"
		} else if i := codeSplit(words[0]); i > 0 {
			first, rest := words[0][:i], words[0][i:]
			if marks {
				term = "(" + term + " | (" + first + " & " + rest + ":*))"
			} else if hasDigit(rest) && !stopWords[first] {
				term = "(" + term + " | " + first + " <-> " + rest + ":*)" // next to each other
			}
		}
		terms = append(terms, term)
	}
	return strings.Join(terms, " & ")
}

// searchTerms splits what was typed into words. Those that may be one code
// (TR-123, AC/DC, AU 717) come together.
func searchTerms(typed string) [][]string {
	if r := []rune(typed); len(r) > maxSearchLength {
		typed = string(r[:maxSearchLength])
	}
	terms, n := [][]string{}, 0
	add := func(code bool, words ...string) {
		words = words[:min(len(words), maxSearchTerms-n)]
		n += len(words)
		if code && len(words) > 1 {
			terms = append(terms, words)
			return
		}
		for _, w := range words {
			// "AU 717": a number after a word of its own.
			if last := len(terms) - 1; last >= 0 && len(terms[last]) == 1 && codeSplit(terms[last][0]+w) == len(terms[last][0]) {
				terms[last] = append(terms[last], w)
			} else {
				terms = append(terms, []string{w})
			}
		}
	}
	for _, chunk := range strings.FieldsFunc(strings.ToLower(typed), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '/'
	}) {
		parts := strings.FieldsFunc(chunk, func(r rune) bool { return r == '/' })
		if len(parts) > 1 && !strings.ContainsFunc(chunk, func(r rune) bool { return r != '/' && !unicode.IsLetter(r) }) {
			add(true, parts...)
			continue
		}
		for _, part := range parts {
			words := strings.FieldsFunc(part, func(r rune) bool { return r == '-' })
			add(len(words) > 1 && strings.ContainsFunc(words[0], unicode.IsLetter), words...)
		}
	}
	return terms
}

func hasDigit(s string) bool { return strings.ContainsFunc(s, unicode.IsDigit) }

// codeSplit is where a code would be written apart: before its last number
// (2 in "1n4007"), or in the middle of four letters ("acdc", "hifi"). 0 when
// nowhere.
func codeSplit(w string) int {
	at, prev := 0, ' '
	for i, r := range w {
		if unicode.IsDigit(r) && unicode.IsLetter(prev) {
			at = i
		}
		prev = r
	}
	if at == 0 && len(w) == 4 && !strings.ContainsFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) {
		return 2
	}
	return at
}
