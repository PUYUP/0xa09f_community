package httpapi

import (
	"reflect"
	"testing"
)

func names(ts []tagRef) []string {
	out := []string{}
	for _, t := range ts {
		out = append(out, t.Name+"/"+t.Label)
	}
	return out
}

func TestExtractTags(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"Recapped the #SMPS, then #smps again. #tubes!", []string{"smps/SMPS", "tubes/tubes"}},
		{"Transistor #2 and C# code, see https://x.org/#anchor", []string{}},
		{"```\n#include <stdio.h>\n``` and `#define X` but #arduino", []string{"arduino/arduino"}},
		{"#a #ok #Nordmende-Fidelio_ #1960s", []string{"ok/ok", "nordmende-fidelio/Nordmende-Fidelio", "1960s/1960s"}},
		{"(#recap) start#no #über", []string{"recap/recap", "über/über"}},
	}
	for _, c := range cases {
		if got := names(extractTags(c.text)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("extractTags(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestNormTag(t *testing.T) {
	for in, want := range map[string]string{"#SMPS": "smps", " tube ": "tube", "valve-amp": "valve-amp"} {
		if got, ok := normTag(in); !ok || got.Name != want {
			t.Errorf("normTag(%q) = %v %v", in, got, ok)
		}
	}
	for _, bad := range []string{"", "#", "a", "12", "two words", "x!"} {
		if _, ok := normTag(bad); ok {
			t.Errorf("normTag(%q) should be refused", bad)
		}
	}
}
