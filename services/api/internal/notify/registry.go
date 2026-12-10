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

func (v View) workshop() string {
	if n := v.Data["workshop_name"]; n != "" {
		return n
	}
	return "a workshop"
}

func (v View) workshopURL(suffix string) string {
	if s := v.Data["workshop_slug"]; s != "" {
		return "/workshops/" + s + suffix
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
		Description:  "The owner deletes a workshop you are a member of. Content made there stays on a09f.",
		EmailDefault: true,
		Render: func(v View) (string, string) {
			return fmt.Sprintf("%s deleted the workshop %s. Content made there stays on a09f.", v.actor(), v.workshop()), "/workshops"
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
