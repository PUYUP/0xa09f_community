package httpapi

import (
	"regexp"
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
// index has them joined too: search_words(), migration 00059). The parts of a
// number (3.4, 1/4W) must follow each other. Only letters and digits survive,
// so nothing typed can be read as tsquery syntax. "" means "no search".
func searchQuery(typed string) string { return tsquery(typed, false) }

// searchMarks is what to mark in a snippet: the words of searchQuery, and the
// halves of a code wherever they are ("IN14" marks the 14 of "IN-14").
func searchMarks(typed string) string { return tsquery(typed, true) }

func tsquery(typed string, marks bool) string {
	terms := []string{}
	for _, t := range searchTerms(typed) {
		words := t.words
		term := strings.Join(words, ":* & ") + ":*"
		if t.number {
			term = "(" + strings.Join(words, " <-> ") + ":*)"
		} else if len(words) > 1 {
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

// numberParts is a number of several parts, maybe with its unit: 3.4, 3,3V,
// 1/4W, 5-12V, 2026-11.
var numberParts = regexp.MustCompile(`^\d+(?:[.,/-]\d+)*[.,/-]\d[\p{L}\d]*$`)

// searchTerm is a word, or several: a code that may be written as one
// (TR-123, AC/DC, AU 717) or the parts of a number.
type searchTerm struct {
	words  []string
	number bool
}

func searchTerms(typed string) []searchTerm {
	if r := []rune(typed); len(r) > maxSearchLength {
		typed = string(r[:maxSearchLength])
	}
	terms, n := []searchTerm{}, 0
	take := func(words []string) []string { // no more than maxSearchTerms in all
		words = words[:min(len(words), maxSearchTerms-n)]
		n += len(words)
		return words
	}
	add := func(code bool, words ...string) {
		words = take(words)
		if code && len(words) > 1 {
			terms = append(terms, searchTerm{words: words})
			return
		}
		for _, w := range words {
			// "AU 717": a number after a word of its own.
			if last := len(terms) - 1; last >= 0 && len(terms[last].words) == 1 && codeSplit(terms[last].words[0]+w) == len(terms[last].words[0]) {
				terms[last].words = append(terms[last].words, w)
			} else {
				terms = append(terms, searchTerm{words: []string{w}})
			}
		}
	}
	split := func(s, keep string) []string {
		return strings.FieldsFunc(s, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(keep, r)
		})
	}
	for _, chunk := range split(strings.ToLower(typed), ".,/-") {
		if number := strings.Trim(chunk, ".,/-"); numberParts.MatchString(number) {
			if words := take(split(number, "")); len(words) > 0 {
				terms = append(terms, searchTerm{words: words, number: len(words) > 1})
			}
			continue
		}
		for _, chunk := range split(chunk, "/-") {
			parts := split(chunk, "-")
			if len(parts) > 1 && !strings.ContainsFunc(chunk, func(r rune) bool { return r != '/' && !unicode.IsLetter(r) }) {
				add(true, parts...)
				continue
			}
			for _, part := range parts {
				words := split(part, "")
				add(len(words) > 1 && strings.ContainsFunc(words[0], unicode.IsLetter), words...)
			}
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
