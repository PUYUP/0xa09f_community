// Package richtext reads what people write in a09f (the editor's HTML, or
// plain text with a little Markdown) as blocks of styled text, to put it
// where neither works: on paper. The site does the same in lib/richtext.ts.
package richtext

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

type Kind int

const (
	Text Kind = iota
	Heading
	Quote
	Code // as written: line breaks and spaces count
	Item // of a list
)

type Span struct {
	Text string
	Bold bool
	Code bool
	Link string // where it leads; "" nowhere
}

type Block struct {
	Kind  Kind
	Level int    // Heading: 1 to 3; Item: how deep, from 0
	Mark  string // Item: "•" or "1."
	Spans []Span
}

// Plain is a block's words, without their looks.
func (b Block) Plain() string {
	var s strings.Builder
	for _, p := range b.Spans {
		s.WriteString(p.Text)
	}
	return s.String()
}

var htmlBlock = regexp.MustCompile(`(?i)^\s*<(p|ol|ul|div|h[1-6]|blockquote|pre)\b`)

// Parse reads a text, whichever way it was written.
func Parse(s string) []Block {
	if htmlBlock.MatchString(s) {
		return fromHTML(s)
	}
	return fromMarkdown(s)
}

// ---- the editor's HTML --------------------------------------------------------------------

type list struct {
	ordered bool
	n       int
}

type reader struct {
	out   []Block
	now   *Block
	bold  int
	code  int
	pre   int
	link  string
	lists []list
}

func (r *reader) open(b Block) {
	r.close()
	r.now = &b
}

func (r *reader) close() {
	if r.now == nil {
		return
	}
	b := *r.now
	r.now = nil
	if b.Kind != Code {
		b.Spans = trimSpans(b.Spans)
	} else if n := len(b.Spans); n > 0 {
		b.Spans[n-1].Text = strings.TrimRight(b.Spans[n-1].Text, "\n")
	}
	if len(b.Spans) > 0 {
		r.out = append(r.out, b)
	}
}

func (r *reader) write(s string) {
	if r.now == nil {
		if strings.TrimSpace(s) == "" {
			return
		}
		r.now = &Block{Kind: Text}
	}
	r.now.Spans = add(r.now.Spans, Span{Text: s, Bold: r.bold > 0, Code: r.code > 0, Link: r.link})
}

var (
	spaces  = regexp.MustCompile(`[ \t\n\r\x{00a0}]+`)
	bullets = []string{"•", "–"}
)

func fromHTML(s string) []Block {
	r := &reader{}
	z := html.NewTokenizer(strings.NewReader(s))
	for {
		kind := z.Next()
		if kind == html.ErrorToken { // the end
			r.close()
			return r.out
		}
		t := z.Token()
		switch kind {
		case html.TextToken:
			if r.pre > 0 {
				r.write(strings.ReplaceAll(t.Data, "\u00a0", " "))
			} else {
				r.write(spaces.ReplaceAllString(t.Data, " "))
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			r.start(t)
		case html.EndTagToken:
			r.end(t.Data)
		}
	}
}

func attr(t html.Token, name string) string {
	for _, a := range t.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func (r *reader) start(t html.Token) {
	switch t.Data {
	case "p", "div":
		if r.now != nil && (r.now.Kind == Quote || r.now.Kind == Item) && len(r.now.Spans) == 0 {
			return // a paragraph inside it: the same block
		}
		r.open(Block{Kind: Text})
	case "h1", "h2", "h3", "h4", "h5", "h6":
		r.open(Block{Kind: Heading, Level: min(int(t.Data[1]-'0'), 3)})
	case "blockquote":
		r.open(Block{Kind: Quote})
	case "pre":
		r.pre++
		r.open(Block{Kind: Code})
	case "ul", "ol":
		r.close()
		r.lists = append(r.lists, list{ordered: t.Data == "ol"})
	case "li":
		if len(r.lists) == 0 {
			r.lists = append(r.lists, list{})
		}
		at := len(r.lists) - 1
		l := &r.lists[at]
		// The editor writes both kinds as <ol>, and says which on each item.
		if kind := attr(t, "data-list"); kind != "" {
			l.ordered = kind == "ordered"
		}
		mark := bullets[min(at, len(bullets)-1)]
		if l.ordered {
			l.n++
			mark = fmt.Sprintf("%d.", l.n)
		}
		r.open(Block{Kind: Item, Level: at, Mark: mark})
	case "br":
		if r.now != nil {
			r.write("\n")
		}
	case "strong", "b":
		r.bold++
	case "code":
		r.code++
	case "a":
		if href := strings.TrimSpace(attr(t, "href")); strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "http://") {
			r.link = href
		}
	}
}

func (r *reader) end(tag string) {
	switch tag {
	case "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote", "li":
		r.close()
	case "pre":
		r.close()
		r.pre = max(r.pre-1, 0)
	case "ul", "ol":
		r.close()
		if n := len(r.lists); n > 0 {
			r.lists = r.lists[:n-1]
		}
	case "strong", "b":
		r.bold = max(r.bold-1, 0)
	case "code":
		r.code = max(r.code-1, 0)
	case "a":
		r.link = ""
	}
}

// add puts a span after others, in the last one when it looks the same.
func add(spans []Span, s Span) []Span {
	if s.Text == "" {
		return spans
	}
	if n := len(spans); n > 0 && spans[n-1].Bold == s.Bold && spans[n-1].Code == s.Code && spans[n-1].Link == s.Link {
		spans[n-1].Text += s.Text
		return spans
	}
	return append(spans, s)
}

// trimSpans drops the space around a block's text.
func trimSpans(spans []Span) []Span {
	for len(spans) > 0 {
		if spans[0].Text = strings.TrimLeft(spans[0].Text, " \n"); spans[0].Text != "" {
			break
		}
		spans = spans[1:]
	}
	for n := len(spans); n > 0; n = len(spans) {
		if spans[n-1].Text = strings.TrimRight(spans[n-1].Text, " \n"); spans[n-1].Text != "" {
			break
		}
		spans = spans[:n-1]
	}
	return spans
}

// ---- plain text and Markdown --------------------------------------------------------------

var (
	fence     = regexp.MustCompile("(?s)```[^\n`]*\n?(.*?)```\n?")
	mdHeading = regexp.MustCompile(`^(#{1,3})\s+(.+)$`)
	mdQuote   = regexp.MustCompile(`^>\s?(.*)$`)
	mdBullet  = regexp.MustCompile(`^[-*]\s+(.+)$`)
	mdNumber  = regexp.MustCompile(`^(\d+)\.\s+(.+)$`)
	mdInline  = regexp.MustCompile("`([^`\n]+)`" + `|\[([^\]]+)\]\((https?://[^\s)]+)\)|\*\*([^*\n]+)\*\*|\*([^*\n]+)\*`)
)

func fromMarkdown(s string) []Block {
	var out []Block
	at := 0
	for _, m := range fence.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, fromLines(s[at:m[0]])...)
		if code := strings.TrimRight(s[m[2]:m[3]], "\n"); code != "" {
			out = append(out, Block{Kind: Code, Spans: []Span{{Text: code}}})
		}
		at = m[1]
	}
	return append(out, fromLines(s[at:])...)
}

func fromLines(s string) []Block {
	var out []Block
	var lines []string // of the text, or of the quote, being read
	kind := Text
	flush := func() {
		if text := strings.Trim(strings.Join(lines, "\n"), "\n"); text != "" {
			out = append(out, Block{Kind: kind, Spans: inline(text)})
		}
		lines, kind = nil, Text
	}
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if m := mdQuote.FindStringSubmatch(line); m != nil {
			if kind != Quote {
				flush()
				kind = Quote
			}
			lines = append(lines, m[1])
			continue
		}
		if kind == Quote {
			flush()
		}
		if m := mdHeading.FindStringSubmatch(line); m != nil {
			flush()
			out = append(out, Block{Kind: Heading, Level: len(m[1]), Spans: inline(m[2])})
		} else if m := mdBullet.FindStringSubmatch(line); m != nil {
			flush()
			out = append(out, Block{Kind: Item, Mark: "•", Spans: inline(m[1])})
		} else if m := mdNumber.FindStringSubmatch(line); m != nil {
			flush()
			out = append(out, Block{Kind: Item, Mark: m[1] + ".", Spans: inline(m[2])})
		} else if strings.TrimSpace(line) == "" {
			flush()
		} else {
			lines = append(lines, line)
		}
	}
	flush()
	return out
}

func inline(s string) []Span {
	var out []Span
	at := 0
	for _, m := range mdInline.FindAllStringSubmatchIndex(s, -1) {
		out = add(out, Span{Text: s[at:m[0]]})
		part := func(i int) string { return s[m[2*i]:m[2*i+1]] }
		switch {
		case m[2] >= 0:
			out = add(out, Span{Text: part(1), Code: true})
		case m[4] >= 0:
			out = add(out, Span{Text: part(2), Link: part(3)})
		case m[8] >= 0:
			out = add(out, Span{Text: part(4), Bold: true})
		default:
			out = add(out, Span{Text: part(5)})
		}
		at = m[1]
	}
	return add(out, Span{Text: s[at:]})
}
