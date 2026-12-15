package httpapi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Every person in a response is found, wherever it sits: behind pointers,
// in slices, in embedded structs of unexported types, and in gin.H maps
// (where a struct held by value is swapped for a pointer to it).
func TestCollectAvatarHolders(t *testing.T) {
	type inner struct {
		Author *commentAuthor `json:"author"`
	}
	type outer struct {
		inner
		People []personRef    `json:"people"`
		Member memberResponse `json:"member"`
		None   *commentAuthor `json:"none"`
		Nested map[string]any `json:"nested"`
	}
	resp := gin.H{
		"one":  outer{inner: inner{Author: &commentAuthor{Handle: "a"}}, People: []personRef{{Handle: "b"}, {Handle: "c"}}, Member: memberResponse{Handle: "d"}, Nested: map[string]any{"x": commentAuthor{Handle: "e"}}},
		"list": []commentAuthor{{Handle: "f"}},
	}
	var v any = resp
	var slots []avatarHolder
	collectAvatarHolders(reflect.ValueOf(&v), &slots, 0)
	got := map[string]bool{}
	for _, h := range slots {
		handle, url := h.avatarSlot()
		got[handle] = true
		u := "https://img/" + handle
		*url = &u
	}
	for _, h := range []string{"a", "b", "c", "d", "e", "f"} {
		if !got[h] {
			t.Errorf("person %q not found (found %v)", h, got)
		}
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range []string{"a", "b", "c", "d", "e", "f"} {
		if !strings.Contains(string(out), `"avatar_url":"https://img/`+h+`"`) {
			t.Errorf("photo of %q missing from %s", h, out)
		}
	}
}
