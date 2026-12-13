package httpapi

import "testing"

func TestBadges(t *testing.T) {
	earned, next := badgesFor(profileStats{RepairsDone: 12, Helped: 1, Entries: 9})
	names := map[string]string{}
	for _, b := range earned {
		names[b.Track] = b.Name
	}
	if names["fixer"] != "Fixer" || names["helper"] != "Helpful" || names["maker"] != "" || names["writer"] != "" {
		t.Fatalf("earned = %+v", earned)
	}
	want := map[string]string{"fixer": "Master fixer", "maker": "First build", "helper": "Problem solver", "writer": "Note taker"}
	for _, n := range next {
		if want[n.Track] != n.Name {
			t.Errorf("next %s = %s, want %s", n.Track, n.Name, want[n.Track])
		}
	}
	earned, next = badgesFor(profileStats{RepairsDone: 60})
	if earned[0].Name != "Master fixer" || earned[0].Level != 3 {
		t.Errorf("top = %+v", earned[0])
	}
	for _, n := range next {
		if n.Track == "fixer" {
			t.Errorf("no next after the top: %+v", n)
		}
	}
	if plural(1, "repairs fixed") != "1 repair fixed" || plural(10, "repairs fixed") != "10 repairs fixed" {
		t.Error("plural")
	}
}
