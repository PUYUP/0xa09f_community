package httpapi

import (
	"testing"
	"time"

	"a09f/api/internal/store"
)

func TestDraftText(t *testing.T) {
	at := func(s string) time.Time { v, _ := time.Parse(time.RFC3339, s); return v }
	one := []store.LogDraftNote{
		{Body: "Started on the power supply", CreatedAt: at("2026-12-13T02:12:00Z")},
		{Body: "", CreatedAt: at("2026-12-13T02:31:00Z")},
	}
	if got := draftText(one, "Asia/Jakarta"); got != "09:12  Started on the power supply\n09:31  (photo)" {
		t.Errorf("one day = %q", got)
	}
	two := append(one, store.LogDraftNote{Body: "C7 replaced", CreatedAt: at("2026-12-14T03:00:00Z")})
	want := "Sun 13 Dec\n09:12  Started on the power supply\n09:31  (photo)\n\nMon 14 Dec\n10:00  C7 replaced"
	if got := draftText(two, "Asia/Jakarta"); got != want {
		t.Errorf("two days = %q", got)
	}
	if got := draftText(one[:1], "Not/AZone"); got != "02:12  Started on the power supply" {
		t.Errorf("bad zone falls back to UTC: %q", got)
	}
}
