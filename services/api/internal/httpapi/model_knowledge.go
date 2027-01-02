package httpapi

// What a model's page adds up from its repairs: the faults people found (the
// same one in several repairs counted together), the parts they replaced and
// where, and what healthy ones measure. Worked out when the page is read, from
// what each repair says and the viewer may see; nothing is written by hand.

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

const (
	maxModelFaults   = 40
	maxModelParts    = 40
	maxModelReadings = 100
	maxPartPlaces    = 12
	maxPartRemoved   = 6
)

// ---- faults -----------------------------------------------------------------------------

type faultCase struct {
	Symptom string       `json:"symptom,omitempty"`
	Cause   string       `json:"cause,omitempty"`
	Fix     string       `json:"fix,omitempty"`
	Status  string       `json:"status,omitempty"`
	Outcome string       `json:"outcome,omitempty"`
	Reason  string       `json:"reason,omitempty"` // why it was not fixed
	Item    modelItemRef `json:"item"`
}

type modelFault struct {
	// What they have in common, as the latest repair that ended says it: its
	// cause, or without one what was done, or why it was not.
	What    string      `json:"what"`
	Repairs int         `json:"repairs"`
	Cases   []faultCase `json:"cases"`
}

// notTelling are words that say something is wrong, not what.
var notTelling = func() map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(`bad broken damaged dead defective failed failing failure fault faulty gone issue
		new old problem replaced replace found one two three several some due caused`) {
		set[w] = true
	}
	return set
}()

var designator = regexp.MustCompile(`^[a-z]{1,2}[0-9]{1,4}[a-z]?$`) // C12, TR3, IC4

// faultWords are the words of a fault that tell it from others, and the
// places on the drawing it names.
func faultWords(text string) (words, places map[string]bool) {
	words, places = map[string]bool{}, map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		switch {
		case designator.MatchString(w):
			places[w] = true
		case len(w) < 2 || stopWords[w] || notTelling[w]:
		default:
			if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
				w = strings.TrimSuffix(w, "s") // capacitors, a capacitor
			}
			words[w] = true
		}
	}
	return words, places
}

func inBoth(a, b map[string]bool) int {
	n := 0
	for w := range a {
		if b[w] {
			n++
		}
	}
	return n
}

// sameFault: most of the shorter one's words are in the other, and they do
// not name different places.
func sameFault(a, b string) bool {
	aw, ap := faultWords(a)
	bw, bp := faultWords(b)
	if len(ap) > 0 && len(bp) > 0 && inBoth(ap, bp) == 0 {
		return false
	}
	both, least := inBoth(aw, bw), min(len(aw), len(bw))
	if least < 2 { // one word: only the same one
		return len(aw) == len(bw) && both == len(aw) && (both > 0 || inBoth(ap, bp) > 0)
	}
	return both >= 2 && both*5 >= least*3
}

func modelFaults(rows []store.ModelFaultsRow) []modelFault {
	out := []modelFault{}
	kinds := []int{} // causes are held against causes only
	for _, r := range rows {
		what, kind := r.Cause, 0
		if what == "" {
			what, kind = r.Fix, 1
		}
		if what == "" {
			what, kind = r.OutcomeReason, 2
		}
		c := faultCase{Symptom: r.Symptom, Cause: r.Cause, Fix: r.Fix, Status: r.Status, Outcome: r.Outcome, Reason: r.OutcomeReason,
			Item: modelItemRef{ID: r.ID, Kind: "device", Name: r.Name, Workshop: feedWorkshop{Slug: r.WorkshopSlug, Name: r.WorkshopName}}}
		at := -1
		for i := range out {
			if kinds[i] == kind && sameFault(out[i].What, what) {
				at = i
				break
			}
		}
		if at < 0 {
			out, kinds = append(out, modelFault{What: what}), append(kinds, kind)
			at = len(out) - 1
		}
		out[at].Cases = append(out[at].Cases, c)
		out[at].Repairs++
	}
	slices.SortStableFunc(out, func(a, b modelFault) int { return b.Repairs - a.Repairs })
	return out[:min(len(out), maxModelFaults)]
}

// ---- parts ------------------------------------------------------------------------------

type modelPart struct {
	Name       string   `json:"name,omitempty"` // "": taken out, nothing said of what went in
	PartNumber string   `json:"part_number,omitempty"`
	Repairs    int      `json:"repairs"`
	Places     []string `json:"places,omitempty"`  // C12, front left: the most often first
	Removed    []string `json:"removed,omitempty"` // what came out
}

// tally counts how often each was said, however it is written, and keeps the
// first way.
type tally struct {
	n    map[string]int
	said map[string]string
	keys []string
}

func (t *tally) add(s string) {
	s = strings.TrimSpace(s)
	key := modelKey(s)
	if key == "" {
		return
	}
	if t.n == nil {
		t.n, t.said = map[string]int{}, map[string]string{}
	}
	if t.n[key] == 0 {
		t.said[key] = s
		t.keys = append(t.keys, key)
	}
	t.n[key]++
}

func (t *tally) top(most int) []string {
	keys := slices.Clone(t.keys)
	slices.SortStableFunc(keys, func(a, b string) int { return t.n[b] - t.n[a] })
	out := []string{}
	for _, k := range keys[:min(len(keys), most)] {
		out = append(out, t.said[k])
	}
	return out
}

// modelParts adds up the parts replaced; from is how many repairs say which.
func modelParts(rows []store.ModelPartsRow) (out []modelPart, from int) {
	type group struct {
		names, numbers, places, removed tally
		items                           map[int64]bool
		lines                           int
	}
	groups, keys, items := map[string]*group{}, []string{}, map[int64]bool{}
	for _, r := range rows {
		items[r.AssetID] = true
		key := modelKey(r.PartNumber)
		if key == "" {
			key = modelKey(r.Name)
		}
		if key == "" {
			key = "out:" + modelKey(r.Removed)
		}
		g := groups[key]
		if g == nil {
			g = &group{items: map[int64]bool{}}
			groups[key], keys = g, append(keys, key)
		}
		g.items[r.AssetID] = true
		g.lines++
		g.names.add(r.Name)
		g.numbers.add(r.PartNumber)
		g.removed.add(r.Removed)
		for _, p := range strings.FieldsFunc(r.Place, func(r rune) bool { return r == ',' || r == ';' }) {
			g.places.add(p)
		}
	}
	slices.SortStableFunc(keys, func(a, b string) int {
		return cmp.Or(len(groups[b].items)-len(groups[a].items), groups[b].lines-groups[a].lines)
	})
	first := func(t tally) string { return strings.Join(t.top(1), "") }
	out = []modelPart{}
	for _, k := range keys[:min(len(keys), maxModelParts)] {
		g := groups[k]
		out = append(out, modelPart{Name: first(g.names), PartNumber: first(g.numbers), Repairs: len(g.items), Places: g.places.top(maxPartPlaces), Removed: g.removed.top(maxPartRemoved)})
	}
	return out, len(items)
}

// ---- readings ---------------------------------------------------------------------------

type measured struct {
	Low     float64 `json:"low"`
	Middle  float64 `json:"middle"`
	High    float64 `json:"high"`
	Repairs int     `json:"repairs"`
}

type modelReading struct {
	Place     string    `json:"place,omitempty"`
	Label     string    `json:"label"`
	Unit      string    `json:"unit,omitempty"`
	Min       *float64  `json:"min,omitempty"` // the limits most repairs give
	Max       *float64  `json:"max,omitempty"`
	Expected  string    `json:"expected,omitempty"`
	Reference string    `json:"reference,omitempty"` // where the limits come from
	Healthy   *measured `json:"healthy,omitempty"`   // after the work, or found good
	Before    *measured `json:"before,omitempty"`    // as it was where the work changed it
}

type modelSheet struct {
	Name string         `json:"name"`
	Rows []modelReading `json:"rows"`
}

func measuredOf(values []float64) *measured {
	if len(values) == 0 {
		return nil
	}
	slices.Sort(values)
	n := len(values)
	middle := values[n/2]
	if n%2 == 0 {
		middle = (values[n/2-1] + values[n/2]) / 2
	}
	return &measured{Low: values[0], Middle: math.Round(middle*1e4) / 1e4, High: values[n-1], Repairs: n}
}

// healthyValue is what a line says a good one measures: the value after the
// work, or the one found when nothing was changed; within the limits, and
// without limits only where the work changed it or the repair ended well.
func healthyValue(r store.ModelReadingsRow) (float64, bool) {
	v := r.AfterValue
	if !v.Valid {
		v = r.BeforeValue
	}
	if !v.Valid || (r.Min.Valid && v.Float64 < r.Min.Float64) || (r.Max.Valid && v.Float64 > r.Max.Float64) {
		return 0, false
	}
	if !r.Min.Valid && !r.Max.Valid && !r.AfterValue.Valid && r.Outcome != "fixed" {
		return 0, false
	}
	return v.Float64, true
}

func modelReadings(rows []store.ModelReadingsRow) []modelSheet {
	type limits struct{ min, max pgtype.Float8 }
	type line struct {
		out             modelReading
		sheet           string
		limits          map[limits]int
		best            limits
		healthy, before []float64
		items           map[int64]bool
	}
	lines, keys := map[string]*line{}, []string{}
	for _, r := range rows {
		// The same place is the same place on any sheet; "Output voltage"
		// without one is the sheet's own.
		sheet := modelKey(r.Sheet)
		key := strings.Join([]string{modelKey(r.Place), modelKey(r.Label), strings.TrimSpace(r.Unit)}, "|")
		if r.Place == "" {
			key = sheet + key
		}
		l := lines[key]
		if l == nil {
			l = &line{sheet: r.Sheet, out: modelReading{Place: r.Place, Label: r.Label, Unit: r.Unit}, limits: map[limits]int{}, items: map[int64]bool{}}
			lines[key], keys = l, append(keys, key)
		}
		l.out.Expected, l.out.Reference = cmp.Or(l.out.Expected, r.Expected), cmp.Or(l.out.Reference, r.Reference)
		if l.items[r.AssetID] { // the newest of an item's sheets says it
			continue
		}
		l.items[r.AssetID] = true
		if r.Min.Valid || r.Max.Valid {
			at := limits{r.Min, r.Max}
			if l.limits[at]++; l.limits[at] > l.limits[l.best] {
				l.best = at
			}
		}
		if v, ok := healthyValue(r); ok {
			l.healthy = append(l.healthy, v)
		}
		if r.BeforeValue.Valid && r.AfterValue.Valid && r.BeforeValue.Float64 != r.AfterValue.Float64 {
			l.before = append(l.before, r.BeforeValue.Float64)
		}
	}
	out := []modelSheet{}
	at, most, n := map[string]int{}, map[string]int{}, 0
	for _, k := range keys {
		l := lines[k]
		l.out.Min, l.out.Max = floatOf(l.best.min), floatOf(l.best.max)
		l.out.Healthy, l.out.Before = measuredOf(l.healthy), measuredOf(l.before)
		if n == maxModelReadings || (l.out.Healthy == nil && l.out.Before == nil && l.out.Min == nil && l.out.Max == nil) {
			continue
		}
		n++
		sheet := modelKey(l.sheet)
		i, ok := at[sheet]
		if !ok {
			i, out = len(out), append(out, modelSheet{Name: l.sheet})
			at[sheet] = i
		}
		out[i].Rows = append(out[i].Rows, l.out)
		most[sheet] = max(most[sheet], len(l.items))
	}
	slices.SortStableFunc(out, func(a, b modelSheet) int { return most[modelKey(b.Name)] - most[modelKey(a.Name)] })
	return out
}
