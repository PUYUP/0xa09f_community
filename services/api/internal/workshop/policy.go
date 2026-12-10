// Package workshop holds the access rules for workshops. Everything here is
// pure (no database), so every rule is unit-tested in isolation.
//
// Roles, highest first: owner > admin > member > viewer.
//
//	                                 owner admin member viewer
//	view workshop and content          ✓     ✓     ✓      ✓
//	create/edit content                ✓     ✓     ✓      -
//	edit settings (name, visibility)   ✓     ✓     -      -
//	invite/manage members & viewers    ✓     ✓     -      -
//	invite/manage admins               ✓     -     -      -
//	transfer ownership, delete         ✓     -     -      -
//	leave                              -     ✓     ✓      ✓   (owner transfers first)
//
// The general rule: you can only manage people ranked below you.
package workshop

import "errors"

type Role string

const (
	Owner  Role = "owner"
	Admin  Role = "admin"
	Member Role = "member"
	Viewer Role = "viewer"
)

func (r Role) rank() int {
	switch r {
	case Owner:
		return 4
	case Admin:
		return 3
	case Member:
		return 2
	case Viewer:
		return 1
	}
	return 0
}

// Valid reports whether r is a known role.
func (r Role) Valid() bool { return r.rank() > 0 }

// Above reports whether r ranks strictly higher than other.
func (r Role) Above(other Role) bool { return r.rank() > other.rank() }

type Action string

const (
	View           Action = "view"
	EditContent    Action = "edit_content"
	EditSettings   Action = "edit_settings"
	ManageMembers  Action = "manage_members"
	TransferOwner  Action = "transfer_ownership"
	DeleteWorkshop Action = "delete"
	Leave          Action = "leave"
)

// minimum role needed for each action
var minRole = map[Action]Role{
	View:           Viewer,
	EditContent:    Member,
	EditSettings:   Admin,
	ManageMembers:  Admin,
	TransferOwner:  Owner,
	DeleteWorkshop: Owner,
}

// Can reports whether a member with role r may perform action a.
func (r Role) Can(a Action) bool {
	if a == Leave {
		return r.Valid() && r != Owner
	}
	need, ok := minRole[a]
	return ok && r.rank() >= need.rank()
}

// Permissions lists every action r may perform, for clients to show or hide
// buttons. The API still checks each request.
func (r Role) Permissions() []Action {
	all := []Action{View, EditContent, EditSettings, ManageMembers, TransferOwner, DeleteWorkshop, Leave}
	out := []Action{}
	for _, a := range all {
		if r.Can(a) {
			out = append(out, a)
		}
	}
	return out
}

var (
	ErrForbidden    = errors.New("you do not have permission to do that")
	ErrInvalidRole  = errors.New("unknown role")
	ErrOwnerRole    = errors.New("ownership can only be given with a transfer")
	ErrOutranked    = errors.New("you can only manage people ranked below you")
	ErrOwnerLeaving = errors.New("the owner must transfer ownership before leaving")
)

// CanInvite: may `actor` invite someone with role `role`?
func CanInvite(actor, role Role) error {
	if !actor.Can(ManageMembers) {
		return ErrForbidden
	}
	if !role.Valid() {
		return ErrInvalidRole
	}
	if role == Owner {
		return ErrOwnerRole
	}
	if !actor.Above(role) {
		return ErrOutranked
	}
	return nil
}

// CanChangeRole: may `actor` change `target` from its current role to `to`?
func CanChangeRole(actor, target, to Role) error {
	if !actor.Can(ManageMembers) {
		return ErrForbidden
	}
	if !to.Valid() {
		return ErrInvalidRole
	}
	if to == Owner || target == Owner {
		return ErrOwnerRole
	}
	if !actor.Above(target) || !actor.Above(to) {
		return ErrOutranked
	}
	return nil
}

// CanRemove: may `actor` remove `target`? Removing yourself is leaving.
func CanRemove(actor, target Role, self bool) error {
	if self {
		if actor == Owner {
			return ErrOwnerLeaving
		}
		return nil
	}
	if !actor.Can(ManageMembers) {
		return ErrForbidden
	}
	if !actor.Above(target) {
		return ErrOutranked
	}
	return nil
}

// Visibility of a workshop to people who are not its members.
type Visibility string

const (
	Private Visibility = "private" // members only
	Members Visibility = "members" // any signed-in a09f member
	Public  Visibility = "public"  // anyone, even signed out
)

func (v Visibility) Valid() bool { return v == Private || v == Members || v == Public }

// CanView decides read access for a caller. `role` is empty for non-members;
// `signedIn` is false for anonymous visitors.
func CanView(v Visibility, role Role, signedIn bool) bool {
	if role.Valid() {
		return true
	}
	switch v {
	case Public:
		return true
	case Members:
		return signedIn
	}
	return false
}
