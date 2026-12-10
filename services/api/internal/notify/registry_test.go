package notify

import (
	"strings"
	"testing"
)

// Every registered kind must render and (if it has one) build an email.
// BuddyPress silently skips components without a usable callback; here a
// missing renderer fails the build's tests instead.
func TestEveryKindRenders(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range All() {
		if seen[k.Key] {
			t.Fatalf("duplicate kind %q", k.Key)
		}
		seen[k.Key] = true
		if k.Label == "" || k.Description == "" || k.Render == nil {
			t.Fatalf("%s: label, description and Render are required", k.Key)
		}
		if k.EmailLocked && !k.HasEmail() {
			t.Fatalf("%s: a locked email setting needs an email", k.Key)
		}
		v := View{Kind: k.Key, ActorName: "Budi", Count: 1, ItemID: 7,
			Data: map[string]string{"workshop_name": "Tube Lab", "workshop_slug": "tube-lab-ab12", "role": "admin"}}
		text, url := k.Render(v)
		if !strings.Contains(text, "Budi") || !strings.HasSuffix(text, ".") || !strings.HasPrefix(url, "/") {
			t.Errorf("%s: bad render %q %q", k.Key, text, url)
		}
		if k.Emailable {
			subject, body := k.EmailMessage(v, "https://a09f.example")
			if !strings.HasPrefix(subject, "[a09f] ") || !strings.Contains(body, "https://a09f.example/") {
				t.Errorf("%s: bad email %q", k.Key, subject)
			}
		}
	}
}

func TestRenderWording(t *testing.T) {
	data := map[string]string{"workshop_name": "Tube Lab", "workshop_slug": "tube-lab-ab12", "role": "admin"}
	cases := []struct {
		kind   string
		others int
		want   string
	}{
		{WorkshopInvited, 0, "Budi invited you to join Tube Lab as an admin."},
		{WorkshopInvitationAccepted, 0, "Budi accepted your invitation to Tube Lab."},
		{WorkshopInvitationAccepted, 2, "Budi and 2 others joined Tube Lab."},
		{WorkshopInvitationDeclined, 1, "Budi and 1 other declined your invitation to Tube Lab."},
		{WorkshopRoleChanged, 0, "Budi changed your role in Tube Lab to Admin."},
		{WorkshopOwnershipTransferred, 0, "Budi made you the owner of Tube Lab."},
		{WorkshopMemberLeft, 0, "Budi left Tube Lab."},
		{WorkshopMemberLeft, 1, "Budi and 1 other left Tube Lab."},
		{WorkshopDeleted, 0, "Budi deleted the workshop Tube Lab. Content made there stays on a09f."},
	}
	for _, c := range cases {
		got, _ := Get(c.kind).Render(View{Kind: c.kind, ActorName: "Budi", OtherActors: c.others, Data: data})
		if got != c.want {
			t.Errorf("%s (others=%d) = %q, want %q", c.kind, c.others, got, c.want)
		}
	}
	if got, _ := Get(WorkshopRemoved).Render(View{Kind: WorkshopRemoved, Data: map[string]string{}}); got != "Someone removed you from a workshop." {
		t.Errorf("fallbacks: %q", got)
	}
}
