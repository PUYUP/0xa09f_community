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
		// What a date tells (not a person) names nobody.
		byNobody := k.Key == CalibrationDue || k.Key == SentOutOverdue
		if strings.Contains(text, "Budi") == byNobody || !strings.HasSuffix(text, ".") || !strings.HasPrefix(url, "/") {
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
		{WorkshopDeleted, 0, "Budi deleted the workshop Tube Lab. Content made there stays."},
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

func TestLikeWording(t *testing.T) {
	item := map[string]string{"workshop_slug": "tube-lab-ab12", "item_section": "repairs", "item_id": "5", "item_name": "Grundig Satellit", "entry_id": "9", "comment_id": "3"}
	cases := []struct {
		kind    string
		others  int
		data    map[string]string
		text, u string
	}{
		{LikeOnPost, 0, map[string]string{"post_id": "20"}, "Budi liked your post.", "/p/20"},
		{LikeOnPost, 4, map[string]string{"post_id": "20"}, "Budi and 4 others liked your post.", "/p/20"},
		{LikeOnEntry, 1, item, "Budi and 1 other liked your logbook entry on Grundig Satellit.", "/w/tube-lab-ab12/repairs/5/log/9"},
		{LikeOnComment, 0, item, "Budi liked your comment on Grundig Satellit.", "/w/tube-lab-ab12/repairs/5/log/9#comment-3"},
		{LikeOnComment, 0, map[string]string{"post_id": "20", "comment_id": "3", "item_name": "a post"}, "Budi liked your comment on a post.", "/p/20#comment-3"},
	}
	for _, c := range cases {
		k := Get(c.kind)
		if k.HasEmail() || !k.Groupable {
			t.Errorf("%s: likes are grouped and never emailed", c.kind)
		}
		text, u := k.Render(View{Kind: c.kind, ActorName: "Budi", OtherActors: c.others, Data: c.data})
		if text != c.text || u != c.u {
			t.Errorf("%s = %q %q, want %q %q", c.kind, text, u, c.text, c.u)
		}
	}
}

func TestMessageWording(t *testing.T) {
	k := Get(MessageNew)
	text, url := k.Render(View{Kind: MessageNew, ActorName: "Budi", Data: map[string]string{"conversation_id": "12"}})
	if text != "Budi sent you a message." || url != "/messages/12" {
		t.Errorf("got %q %q", text, url)
	}
	ws := map[string]string{"conversation_id": "12", "workshop_name": "Cal Lab"}
	if text, _ := k.Render(View{ActorName: "Budi", Data: ws}); text != "Budi of Cal Lab sent you a message." {
		t.Errorf("answer from a workshop: %q", text)
	}
	ws["to_workshop"] = "1"
	if text, _ := k.Render(View{ActorName: "Budi", Data: ws}); text != "Budi sent Cal Lab a message." {
		t.Errorf("question to a workshop: %q", text)
	}
	if !k.Throttled || !k.EmailDefault {
		t.Error("messages are emailed by default, at most one per conversation every 15 minutes")
	}
}
