package httpapi

import (
	"testing"

	"a09f/api/internal/store"
)

func TestEnginesOfGenerations(t *testing.T) {
	rows := []store.ModelEnginesRow{ // as the query gives them: most vehicles first
		{GenerationKey: "e30", EngineKey: "m20b25", Code: "M20B25", Vehicles: 4},
		{GenerationKey: "e36", EngineKey: "m50b25", Code: "M50B25", Vehicles: 3},
		{GenerationKey: "", EngineKey: "m50b25", Code: "m50 b25", Vehicles: 2},
		{GenerationKey: "e36", EngineKey: "m52b25", Code: "M52B25", Vehicles: 1},
	}
	all := enginesOf(rows, func(string) bool { return true })
	if len(all) != 3 || all[0] != (modelEngine{"M50B25", 5}) || all[1] != (modelEngine{"M20B25", 4}) {
		t.Errorf("all: %v", all)
	}
	one := enginesOf(rows, func(g string) bool { return g == "e36" })
	if len(one) != 2 || one[0] != (modelEngine{"M50B25", 3}) {
		t.Errorf("e36: %v", one)
	}
	if none := enginesOf(rows, func(g string) bool { return g == "e21" }); none == nil || len(none) != 0 {
		t.Errorf("none: %v", none)
	}
}

func TestHasModel(t *testing.T) {
	for _, c := range []struct {
		field, kind string
		want        bool
	}{{"electronics", "device", true}, {"vehicle", "device", true}, {"vehicle", "project", true}, {"electronics", "project", false}, {"both", "tool", true}, {"vehicle", "part", false}} {
		if got := hasModel(c.field, c.kind); got != c.want {
			t.Errorf("%s %s: %v", c.field, c.kind, got)
		}
	}
}
