package richtext

import (
	"fmt"
	"strings"
	"testing"
)

// show writes blocks in short: "text:a <b>c</b>".
func show(blocks []Block) string {
	kinds := map[Kind]string{Text: "text", Heading: "h", Quote: "quote", Code: "code", Item: "item"}
	var out []string
	for _, b := range blocks {
		s := kinds[b.Kind]
		if b.Kind == Heading {
			s += fmt.Sprint(b.Level)
		}
		if b.Kind == Item {
			s += strings.Repeat(">", b.Level) + b.Mark
		}
		s += ":"
		for _, p := range b.Spans {
			t := p.Text
			if p.Bold {
				t = "<b>" + t + "</b>"
			}
			if p.Code {
				t = "<c>" + t + "</c>"
			}
			if p.Link != "" {
				t = "[" + t + "](" + p.Link + ")"
			}
			s += t
		}
		out = append(out, s)
	}
	return strings.Join(out, "|")
}

func TestParse(t *testing.T) {
	for in, want := range map[string]string{
		"": "",
		"Replaced C12.\nHum gone.\n\nFM still weak.":                                              "text:Replaced C12.\nHum gone.|text:FM still weak.",
		"## Found\n- **C12** dry\n- `R7` open\n1. Order\n2. Fit\n> as the *manual* says":          "h2:Found|item•:<b>C12</b> dry|item•:<c>R7</c> open|item1.:Order|item2.:Fit|quote:as the manual says",
		"See [the forum](https://example.com/a) now":                                              "text:See [the forum](https://example.com/a) now",
		"Dump:\n```hex\n00 01\n  02\n```\nDone":                                                   "text:Dump:|code:00 01\n  02|text:Done",
		"2 * 3 * 4 < 5":                                                                           "text:2  3  4 < 5",
		"<p>Replaced <strong>C12</strong> &amp;&nbsp;C13.<br>Hum gone.</p><p><br></p><p>Next</p>": "text:Replaced <b>C12</b> & C13.\nHum gone.|text:Next",
		`<ol><li data-list="bullet">one</li><li data-list="bullet">two</li></ol><ol><li data-list="ordered">a</li><li data-list="ordered">b</li></ol>`: "item•:one|item•:two|item1.:a|item2.:b",
		"<ul><li><p>one</p><ul><li>in it</li></ul></li><li>two</li></ul>":                                                                              "item•:one|item>–:in it|item•:two",
		"<h1>Bench</h1><blockquote><p>quoted</p></blockquote><pre>a\n  b\n</pre>":                                                                      "h1:Bench|quote:quoted|code:a\n  b",
		`<p>See <a href="https://example.com">it</a>, <a href="javascript:x()">not this</a></p>`:                                                       "text:See [it](https://example.com), not this",
		"<p>open <b>never closed": "text:open <b>never closed</b>",
		"<p></p><ul></ul>":        "",
	} {
		if got := show(Parse(in)); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestPlain(t *testing.T) {
	if got := Parse("<p>a <b>b</b> c</p>")[0].Plain(); got != "a b c" {
		t.Errorf("%q", got)
	}
}
