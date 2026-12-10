package workshop

import (
	"errors"
	"slices"
	"testing"
)

func TestCan(t *testing.T) {
	cases := []struct {
		role Role
		yes  []Action
	}{
		{Owner, []Action{View, EditContent, EditSettings, ManageMembers, TransferOwner, DeleteWorkshop}},
		{Admin, []Action{View, EditContent, EditSettings, ManageMembers, Leave}},
		{Member, []Action{View, EditContent, Leave}},
		{Viewer, []Action{View, Leave}},
		{Role(""), nil},
		{Role("superuser"), nil},
	}
	all := []Action{View, EditContent, EditSettings, ManageMembers, TransferOwner, DeleteWorkshop, Leave}
	for _, c := range cases {
		for _, a := range all {
			want := slices.Contains(c.yes, a)
			if got := c.role.Can(a); got != want {
				t.Errorf("%q.Can(%q) = %v, want %v", c.role, a, got, want)
			}
		}
		if got := c.role.Permissions(); !slices.Equal(got, append([]Action{}, c.yes...)) && !(len(got) == 0 && len(c.yes) == 0) {
			t.Errorf("%q.Permissions() = %v, want %v", c.role, got, c.yes)
		}
	}
}

func TestCanInvite(t *testing.T) {
	cases := []struct {
		actor, role Role
		want        error
	}{
		{Owner, Admin, nil},
		{Owner, Member, nil},
		{Owner, Viewer, nil},
		{Owner, Owner, ErrOwnerRole},
		{Admin, Member, nil},
		{Admin, Viewer, nil},
		{Admin, Admin, ErrOutranked}, // only the owner creates admins
		{Member, Viewer, ErrForbidden},
		{Viewer, Viewer, ErrForbidden},
		{Owner, Role("boss"), ErrInvalidRole},
	}
	for _, c := range cases {
		if got := CanInvite(c.actor, c.role); !errors.Is(got, c.want) {
			t.Errorf("CanInvite(%s, %s) = %v, want %v", c.actor, c.role, got, c.want)
		}
	}
}

func TestCanChangeRole(t *testing.T) {
	cases := []struct {
		actor, target, to Role
		want              error
	}{
		{Owner, Admin, Member, nil},
		{Owner, Member, Admin, nil},
		{Owner, Viewer, Member, nil},
		{Owner, Member, Owner, ErrOwnerRole}, // transfer instead
		{Admin, Member, Viewer, nil},
		{Admin, Viewer, Member, nil},
		{Admin, Member, Admin, ErrOutranked},   // cannot create admins
		{Admin, Admin, Member, ErrOutranked},   // cannot demote a peer
		{Admin, Owner, Member, ErrOwnerRole},   // cannot touch the owner
		{Member, Viewer, Member, ErrForbidden}, // members do not manage people
		{Owner, Member, Role("x"), ErrInvalidRole},
	}
	for _, c := range cases {
		if got := CanChangeRole(c.actor, c.target, c.to); !errors.Is(got, c.want) {
			t.Errorf("CanChangeRole(%s, %s -> %s) = %v, want %v", c.actor, c.target, c.to, got, c.want)
		}
	}
}

func TestCanRemove(t *testing.T) {
	cases := []struct {
		actor, target Role
		self          bool
		want          error
	}{
		{Owner, Admin, false, nil},
		{Owner, Viewer, false, nil},
		{Admin, Member, false, nil},
		{Admin, Admin, false, ErrOutranked},
		{Admin, Owner, false, ErrOutranked},
		{Member, Viewer, false, ErrForbidden},
		{Member, Member, true, nil}, // leaving
		{Viewer, Viewer, true, nil},
		{Admin, Admin, true, nil},
		{Owner, Owner, true, ErrOwnerLeaving},
	}
	for _, c := range cases {
		if got := CanRemove(c.actor, c.target, c.self); !errors.Is(got, c.want) {
			t.Errorf("CanRemove(%s, %s, self=%v) = %v, want %v", c.actor, c.target, c.self, got, c.want)
		}
	}
}

func TestCanView(t *testing.T) {
	cases := []struct {
		v        Visibility
		role     Role
		signedIn bool
		want     bool
	}{
		{Private, Viewer, true, true},
		{Private, "", true, false},
		{Private, "", false, false},
		{Members, "", true, true},
		{Members, "", false, false},
		{Public, "", false, true},
	}
	for _, c := range cases {
		if got := CanView(c.v, c.role, c.signedIn); got != c.want {
			t.Errorf("CanView(%s, %q, %v) = %v, want %v", c.v, c.role, c.signedIn, got, c.want)
		}
	}
}
