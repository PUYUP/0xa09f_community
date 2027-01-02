// Package notify is a09f's notification system, modelled on BuddyPress
// (bp-notifications):
//
//   - a notification row only points at what happened (recipient, kind,
//     actor, item_id, secondary_item_id), like wp_bp_notifications;
//   - its sentence is rendered when displayed, by the Kind registered here
//     (BuddyPress: the component's notification_callback);
//   - similar notifications are grouped when listed, with a total count;
//   - an unread duplicate is refreshed, never repeated (allow_duplicate=false).
//
// Adding a notification type = adding one Kind below. registry_test.go
// checks that every kind renders.
package notify

import (
	"fmt"
	"strings"
	"time"

	"a09f/api/internal/news"
)

// Kind keys. Prefix = the feature (BuddyPress component_name), rest = the
// event (component_action).
const (
	WorkshopInvited              = "workshop.invited"
	WorkshopInvitationAccepted   = "workshop.invitation_accepted"
	WorkshopInvitationDeclined   = "workshop.invitation_declined"
	WorkshopRoleChanged          = "workshop.role_changed"
	WorkshopRemoved              = "workshop.removed"
	WorkshopOwnershipTransferred = "workshop.ownership_transferred"
	WorkshopMemberLeft           = "workshop.member_left"
	WorkshopDeleted              = "workshop.deleted"
	CommentOnEntry               = "comment.on_entry"
	CommentOnItem                = "comment.on_item"
	CommentOnPost                = "comment.on_post"
	CommentReply                 = "comment.reply"
	CommentThread                = "comment.thread"
	CommentMention               = "comment.mention"
	CommentHelped                = "comment.helped"
	HelpAsked                    = "help.asked"
	LikeOnPost                   = "like.on_post"
	LikeOnEntry                  = "like.on_entry"
	LikeOnComment                = "like.on_comment"
	MessageNew                   = "message.new"
	DigestWeekly                 = "digest.weekly"
	FollowNews                   = news.Kind
	FollowsYou                   = "follow.you"
	FollowsItem                  = "follow.item"
	FollowsWorkshop              = "follow.workshop"
	HandoverOffered              = "handover.offered"
	HandoverAccepted             = "handover.accepted"
	HandoverDeclined             = "handover.declined"
	CalibrationDue               = "tool.calibration_due"
	SentOutOverdue               = "vehicle.sent_out_overdue"
)

// View is what a renderer sees: the stored row plus who did it, and for
// grouped notifications how many there are.
type View struct {
	Kind        string
	ActorName   string
	OtherActors int // grouped: how many other people did the same
	Count       int // grouped: total notifications in the group (>= 1)
	ItemID      int64
	SecondaryID int64
	Data        map[string]string
}

func (v View) actor() string {
	if v.ActorName == "" {
		return "Someone"
	}
	return v.ActorName
}

// actors is "Budi", "Budi and 1 other" or "Budi and 3 others".
func (v View) actors() string {
	switch v.OtherActors {
	case 0:
		return v.actor()
	case 1:
		return v.actor() + " and 1 other"
	}
	return fmt.Sprintf("%s and %d others", v.actor(), v.OtherActors)
}

func (v View) follow() string {
	if v.OtherActors == 0 {
		return "follows"
	}
	return "follow"
}

func (v View) workshop() string {
	if n := v.Data["workshop_name"]; n != "" {
		return n
	}
	return "a workshop"
}

// item names the repair or project a comment is about.
func (v View) item() string {
	if n := v.Data["item_name"]; n != "" {
		return n
	}
	return "an item"
}

// commentURL opens the comment: under its post, in its logbook entry's
// page, or in the item's discussion.
func (v View) commentURL() string {
	if p := v.Data["post_id"]; p != "" {
		return "/p/" + p + "#comment-" + v.Data["comment_id"]
	}
	slug, section, id := v.Data["workshop_slug"], v.Data["item_section"], v.Data["item_id"]
	if slug == "" || section == "" || id == "" {
		return "/workshops"
	}
	anchor := "#comment-" + v.Data["comment_id"]
	if e := v.Data["entry_id"]; e != "" {
		return "/w/" + slug + "/" + section + "/" + id + "/log/" + e + anchor
	}
	return "/w/" + slug + "/" + section + "/" + id + "?tab=discussion" + anchor
}

// entryURL opens a logbook entry on its own page.
func (v View) entryURL() string {
	if v.Data["entry_id"] == "" {
		return v.itemURL()
	}
	return v.itemURL() + "/log/" + v.Data["entry_id"]
}

// itemURL opens the repair or project itself.
func (v View) itemURL() string {
	slug, section, id := v.Data["workshop_slug"], v.Data["item_section"], v.Data["item_id"]
	if slug == "" || section == "" || id == "" {
		return "/workshops"
	}
	return "/w/" + slug + "/" + section + "/" + id
}

func (v View) workshopURL(suffix string) string {
	if s := v.Data["workshop_slug"]; s != "" {
		return "/w/" + s + suffix
	}
	return "/workshops"
}

func roleWord(r string) string {
	if r == "" {
		return "a new role"
	}
	return strings.ToUpper(r[:1]) + r[1:]
}

// Kind describes one type of notification.
type Kind struct {
	Key         string
	Label       string // settings page
	Description string // settings page
	// Email behaviour. EmailDefault applies until the member changes it,
	// unless EmailLocked. OwnEmail means the action already sends its own
	// email (e.g. the invitation email), so the notifier must not add one.
	EmailDefault bool
	EmailLocked  bool
	OwnEmail     bool
	// Groupable kinds are collapsed per item when listed ("Budi and 2 others").
	Groupable bool

	Render func(v View) (text, url string)
	// Emailable kinds can also be delivered by email (see EmailMessage).
	Emailable bool
	// Throttled emails: at most one per conversation every 15 minutes, the
	// rest in one "N new comments" email (see Notifier.Add).
	Throttled bool
}

var kinds = []Kind{
	{
		Key:          WorkshopInvited,
		Label:        "Workshop invitations",
		Description:  "Someone invites you to join their workshop. The invitation email is always sent.",
		EmailDefault: true, EmailLocked: true, OwnEmail: true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s invited you to join %s as %s.", v.actor(), v.workshop(), article(v.Data["role"])), "/workshops"
		},
	},
	{
		Key:         WorkshopInvitationAccepted,
		Label:       "Invitation accepted",
		Description: "Someone accepts an invitation you sent.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			if v.OtherActors > 0 {
				return fmt.Sprintf("%s joined %s.", v.actors(), v.workshop()), v.workshopURL("/members")
			}
			return fmt.Sprintf("%s accepted your invitation to %s.", v.actor(), v.workshop()), v.workshopURL("/members")
		},
		Emailable: true,
	},
	{
		Key:         WorkshopInvitationDeclined,
		Label:       "Invitation declined",
		Description: "Someone declines an invitation you sent.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s declined your invitation to %s.", v.actors(), v.workshop()), v.workshopURL("/members")
		},
		Emailable: true,
	},
	{
		Key:         WorkshopRoleChanged,
		Label:       "Your role changes",
		Description: "Someone changes your role in a workshop.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s changed your role in %s to %s.", v.actor(), v.workshop(), roleWord(v.Data["role"])), v.workshopURL("")
		},
		Emailable: true,
	},
	{
		Key:         WorkshopRemoved,
		Label:       "Removed from a workshop",
		Description: "Someone removes you from a workshop.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s removed you from %s.", v.actor(), v.workshop()), "/workshops"
		},
		Emailable: true,
	},
	{
		Key:          WorkshopOwnershipTransferred,
		Label:        "Ownership given to you",
		Description:  "Someone makes you the owner of a workshop.",
		EmailDefault: true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s made you the owner of %s.", v.actor(), v.workshop()), v.workshopURL("")
		},
		Emailable: true,
	},
	{
		Key:         WorkshopMemberLeft,
		Label:       "Someone leaves your workshop",
		Description: "A member leaves a workshop you own.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s left %s.", v.actors(), v.workshop()), v.workshopURL("/members")
		},
		Emailable: true,
	},
	{
		Key:          WorkshopDeleted,
		Label:        "A workshop you are in is deleted",
		Description:  "The owner deletes a workshop you are a member of. Content made there stays.",
		EmailDefault: true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s deleted the workshop %s. Content made there stays.", v.actor(), v.workshop()), "/workshops"
		},
		Emailable: true,
	},
	{
		Key:         CommentOnEntry,
		Label:       "Comments on your logbook entries",
		Description: "Someone comments on an entry you wrote.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s commented on your logbook entry on %s.", v.actors(), v.item()), v.commentURL()
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		Key:         CommentOnItem,
		Label:       "Comments on your repairs and projects",
		Description: "Someone comments in the discussion of a repair or project you added.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s commented on %s.", v.actors(), v.item()), v.commentURL()
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		Key:         CommentOnPost,
		Label:       "Comments on your posts",
		Description: "Someone comments on a post of yours.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s commented on your post.", v.actors()), v.commentURL()
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		Key:         CommentReply,
		Label:       "Replies to your comments",
		Description: "Someone replies to a comment of yours.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s replied to your comment on %s.", v.actors(), v.item()), v.commentURL()
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		Key:         CommentThread,
		Label:       "Replies in threads you joined",
		Description: "Someone replies in a comment thread you wrote in.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s replied in a thread you joined on %s.", v.actors(), v.item()), v.commentURL()
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		Key:         CommentMention,
		Label:       "Mentions",
		Description: "Someone mentions you (@your-handle) in a comment.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s mentioned you in a comment on %s.", v.actor(), v.item()), v.commentURL()
		},
		Emailable: true, EmailDefault: true,
	},
	{
		Key:         CommentHelped,
		Label:       "Your comment helped",
		Description: "Someone marks a comment of yours as the one that helped.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s marked your comment on %s as helpful.", v.actor(), v.item()), v.commentURL()
		},
		Emailable: true,
	},
	{
		Key:         HelpAsked,
		Label:       "Help requests",
		Description: "A repair or project in your workshops, or one you commented on, asks for help.",
		Render: func(v View) (string, string) {
			text := fmt.Sprintf("%s asked for help with %s.", v.actor(), v.item())
			if n := v.Data["note"]; n != "" {
				text = fmt.Sprintf("%s asked for help with %s: \u201c%s\u201d", v.actor(), v.item(), n)
			}
			return text, v.itemURL()
		},
		Emailable: true, EmailDefault: true,
	},
	// Handing an item over to someone else's workshop (httpapi/handovers.go).
	{
		Key:         HandoverOffered,
		Label:       "Items handed over to you",
		Description: "Someone offers you a repair, project or tool with its logbook, to go on with in a workshop of yours.",
		Render: func(v View) (string, string) {
			url := "/workshops"
			if id := v.Data["handover_id"]; id != "" {
				url = "/handovers/" + id
			}
			return fmt.Sprintf("%s wants to hand %s over to you, with its logbook.", v.actor(), v.item()), url
		},
		Emailable: true, EmailDefault: true,
	},
	{
		Key:         HandoverAccepted,
		Label:       "Handover accepted",
		Description: "Someone accepts an item you handed over.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s accepted %s. It is in their workshop now.", v.actor(), v.item()), v.workshopURL("/handed-over")
		},
		Emailable: true, EmailDefault: true,
	},
	{
		Key:         HandoverDeclined,
		Label:       "Handover declined",
		Description: "Someone declines an item you wanted to hand over.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s declined %s. It stays in %s.", v.actor(), v.item(), v.workshop()), v.itemURL()
		},
		Emailable: true,
	},
	// Tools to calibrate (package calibration).
	{
		Key:         CalibrationDue,
		Label:       "Calibrations due",
		Description: "A tool in a workshop you run, or one whose calibration you wrote down, is due for its next one within two weeks.",
		Render: func(v View) (string, string) {
			when := "soon"
			if t, err := time.Parse(time.DateOnly, v.Data["due_on"]); err == nil {
				when = "on " + t.Format("Jan 2, 2006")
			}
			return fmt.Sprintf("%s in %s is due for calibration %s.", v.item(), v.workshop(), when), v.itemURL()
		},
		Emailable: true,
	},
	// Parts of a vehicle that should have been back (package sentout).
	{
		Key:         SentOutOverdue,
		Label:       "Parts that should be back",
		Description: "Parts of a vehicle in a workshop you run, or that you sent out, were promised for a day that has passed.",
		Render: func(v View) (string, string) {
			what, are := "A part", "is"
			if n := v.Data["parts"]; n != "" && n != "1" {
				what, are = n+" parts", "are"
			}
			from, when := v.Data["shop"], ""
			if from == "" {
				from = "who works on it"
			}
			if t, err := time.Parse(time.DateOnly, v.Data["promised_on"]); err == nil {
				when = ", promised for " + t.Format("Jan 2, 2006")
			}
			return fmt.Sprintf("%s of %s in %s %s not back from %s%s.", what, v.item(), v.workshop(), are, from, when), v.itemURL() + "?tab=bags"
		},
		// By email too: with the car in pieces nobody looks in here for weeks,
		// and it comes once for each promised day.
		Emailable: true, EmailDefault: true,
	},
	// Likes: in the app only (no email), one line per post, entry or comment
	// while unread; once read, new likes start a new line.
	{
		Key:         LikeOnPost,
		Label:       "Likes on your posts",
		Description: "Someone likes a post of yours. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s liked your post.", v.actors()), "/p/" + v.Data["post_id"]
		},
	},
	{
		Key:         LikeOnEntry,
		Label:       "Likes on your logbook entries",
		Description: "Someone likes an entry you wrote. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s liked your logbook entry on %s.", v.actors(), v.item()), v.entryURL()
		},
	},
	{
		Key:         LikeOnComment,
		Label:       "Likes on your comments",
		Description: "Someone likes a comment of yours. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s liked your comment on %s.", v.actors(), v.item()), v.commentURL()
		},
	},
	// Following (package news): one line per thing followed while unread. The
	// email is a daily one of its own, with every line not looked at yet.
	{
		Key:         FollowNews,
		Label:       "News from what you follow",
		Description: "New logbook entries, repairs, projects and photos of the items, workshops, models and people you follow: one line for each of them, and at most one email a day.",
		Render: func(v View) (string, string) {
			if v.Data["of"] == "" { // an old or odd one
				return fmt.Sprintf("%s has news for you.", v.actor()), "/following"
			}
			return news.Text(v.actor(), v.Data)
		},
		EmailDefault: true, OwnEmail: true,
	},
	{
		Key:         FollowsYou,
		Label:       "New followers",
		Description: "Someone follows you. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			if v.OtherActors == 0 && v.Data["handle"] != "" {
				return fmt.Sprintf("%s follows you.", v.actor()), "/u/" + v.Data["handle"]
			}
			return fmt.Sprintf("%s %s you.", v.actors(), v.follow()), "/notifications"
		},
	},
	{
		Key:         FollowsWorkshop,
		Label:       "New followers of your workshop",
		Description: "Someone follows a workshop you own. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s %s %s.", v.actors(), v.follow(), v.workshop()), v.workshopURL("")
		},
	},
	{
		Key:         FollowsItem,
		Label:       "New followers of your repairs, projects and tools",
		Description: "Someone follows an item you added. Shown here only, never by email.",
		Groupable:   true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s %s %s.", v.actors(), v.follow(), v.item()), v.itemURL()
		},
	},
	{
		// Email only: the Messages icon in the header shows new messages, so
		// they have no line in the notification list (Notifier.Email).
		Key:         MessageNew,
		Label:       "Private messages",
		Description: "Someone sends you, or a workshop you answer for, a private message. At most one email per conversation every 15 minutes.",
		Render: func(v View) (string, string) {
			url := "/messages"
			if c := v.Data["conversation_id"]; c != "" {
				url += "/" + c
			}
			switch {
			case v.Data["to_workshop"] != "": // to its owner and admins
				return fmt.Sprintf("%s sent %s a message.", v.actor(), v.workshop()), url
			case v.Data["workshop_name"] != "": // an answer from the workshop
				return fmt.Sprintf("%s of %s sent you a message.", v.actor(), v.workshop()), url
			}
			return fmt.Sprintf("%s sent you a message.", v.actor()), url
		},
		Emailable: true, EmailDefault: true, Throttled: true,
	},
	{
		// Not a notification: the weekly summary email (package digest), off
		// unless chosen. Listed here so it is chosen on the Email settings page.
		Key:         DigestWeekly,
		Label:       "Weekly summary",
		Description: "Once a week, on Monday: what happened in your workshops, who needs help and what was solved.",
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s, here is your week on a09f.", v.actor()), "/"
		},
		Emailable: true,
	},
}

var byKey = func() map[string]*Kind {
	m := make(map[string]*Kind, len(kinds))
	for i := range kinds {
		m[kinds[i].Key] = &kinds[i]
	}
	return m
}()

// Get returns the registered kind, or nil.
func Get(key string) *Kind { return byKey[key] }

// All lists every kind in display order.
func All() []Kind { return kinds }

// HasEmail reports whether the member can receive this kind by email at all.
func (k *Kind) HasEmail() bool { return k.Emailable || k.OwnEmail }

func article(role string) string {
	if role == "" {
		return "a member"
	}
	if strings.ContainsRune("aeiou", rune(role[0])) {
		return "an " + role
	}
	return "a " + role
}

// EmailMessage turns the rendered sentence into a short email with a link.
func (k *Kind) EmailMessage(v View, frontendURL string) (subject, body string) {
	text, url := k.Render(v)
	body = fmt.Sprintf("Hello,\n\n%s\n\nOpen a09f: %s%s\n\nYou can choose which emails you get at %s/settings/notifications\n\na09f\n",
		text, frontendURL, url, frontendURL)
	return "[a09f] " + strings.TrimSuffix(text, "."), body
}

// GroupableKinds lists the kinds collapsed per item (the bell counts lines).
func GroupableKinds() []string {
	var out []string
	for _, k := range kinds {
		if k.Groupable {
			out = append(out, k.Key)
		}
	}
	return out
}
