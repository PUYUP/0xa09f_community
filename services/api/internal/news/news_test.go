package news

import (
	"testing"
	"time"

	"a09f/api/internal/store"
)

func row(follow int64, of, typ string) store.NewsForRow {
	return store.NewsForRow{UserID: 1, FollowID: follow, Notify: true, ActorID: 9, Type: typ, Of: of, AssetID: 5, AssetKind: "device", AssetName: "Grundig 5040", Brand: "Grundig", Model: "5040 W/3D",
		BrandKey: "grundig", ModelKey: "5040w3d", Field: "electronics", EntryID: 7, PostID: 8, WorkshopSlug: "tube-lab", WorkshopName: "Tube Lab", ActorHandle: "budi", ActorName: "Budi"}
}

func TestOneLinePerFollow(t *testing.T) {
	off := row(3, "item", "entry")
	off.Notify = false
	titled := row(1, "item", "entry")
	titled.EntryTitle = "Power supply"
	got := lines([]store.NewsForRow{row(1, "item", "entry"), row(2, "workshop", "item"), off, titled, row(4, "model", "help"), row(5, "person", "post"), row(6, "item", "solved")})
	want := []struct{ text, url string }{
		{"2 updates on Grundig 5040, the latest by Budi.", "/w/tube-lab/repairs/5"},
		{"Budi started Grundig 5040 at Tube Lab.", "/w/tube-lab/repairs/5"},
		{"Budi asked for help with Grundig 5040 at Tube Lab.", "/w/tube-lab/repairs/5?tab=discussion"},
		{"Budi shared photos at Tube Lab.", "/p/8"},
		{"Budi closed a problem with Grundig 5040 as solved.", "/w/tube-lab/repairs/5?tab=discussion"},
	}
	if len(got) != len(want) {
		t.Fatalf("%d lines, want %d", len(got), len(want))
	}
	for i, w := range want {
		if text, url := Text("Budi", got[i].data); text != w.text || url != w.url {
			t.Errorf("line %d: %q %q, want %q %q", i, text, url, w.text, w.url)
		}
	}
	if text, url := Text("Budi", lines([]store.NewsForRow{titled})[0].data); text != "Budi added “Power supply” to the logbook of Grundig 5040." || url != "/w/tube-lab/repairs/5/log/7" {
		t.Errorf("an entry: %q %q", text, url)
	}
}

func TestHomes(t *testing.T) {
	for of, want := range map[string]struct{ text, url string }{
		"workshop": {"3 updates from Tube Lab, the latest by Budi.", "/w/tube-lab"},
		"person":   {"3 updates from Budi.", "/u/budi"},
		"model":    {"3 updates on Grundig 5040 W/3D, the latest by Budi.", "/models/grundig/5040w3d"},
	} {
		d := describe(row(1, of, "entry"))
		d["count"] = "3"
		if text, url := Text("Budi", d); text != want.text || url != want.url {
			t.Errorf("%s: %q %q", of, text, url)
		}
	}
}

func TestDaily(t *testing.T) {
	at := func(s string) time.Time { x, _ := time.Parse(time.RFC3339, s); return x }
	for from, want := range map[string]string{"2027-01-02T03:00:00Z": "2027-01-02T16:00:00Z", "2027-01-02T16:00:00Z": "2027-01-03T16:00:00Z", "2027-01-31T20:00:00Z": "2027-02-01T16:00:00Z"} {
		if got := (daily{}).Next(at(from)); !got.Equal(at(want)) {
			t.Errorf("after %s: %s, want %s", from, got, want)
		}
	}
}

func TestNewsOfAGeneration(t *testing.T) {
	r := row(1, "model", "entry")
	r.Brand, r.Model, r.BrandKey, r.ModelKey, r.Field = "BMW", "325i", "bmw", "325i", "vehicle"
	whole := lines([]store.NewsForRow{r, r})[0].data
	r.Generation, r.GenerationKey = "E30", "e30"
	one := lines([]store.NewsForRow{r, r})[0].data
	if text, url := Text("Budi", whole); text != "2 updates on BMW 325i, the latest by Budi." || url != "/models/vehicles/bmw/325i" {
		t.Errorf("the model: %q %q", text, url)
	}
	if text, url := Text("Budi", one); text != "2 updates on BMW 325i E30, the latest by Budi." || url != "/models/vehicles/bmw/325i/e30" {
		t.Errorf("its generation: %q %q", text, url)
	}
}
