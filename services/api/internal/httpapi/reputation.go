package httpapi

// Reputation: what a person did on a09f, on their profile (repairs fixed,
// projects working, answers that helped, ...) and simple badges earned from
// those numbers. Counted only where the viewer may look (see
// reputation.sql), never stored: nothing to fall out of step.

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"a09f/api/internal/store"
)

type profileStats struct {
	RepairsDone     int32 `json:"repairs_done"`
	ProjectsWorking int32 `json:"projects_working"`
	Entries         int32 `json:"entries"`
	Comments        int32 `json:"comments"`
	Helped          int32 `json:"helped"`      // answers marked as the one that helped (by others)
	HelpSolved      int32 `json:"help_solved"` // help requests those answers solved
	LikesReceived   int32 `json:"likes_received"`
}

type badge struct {
	Key         string `json:"key"`   // track-level, e.g. helper-2
	Track       string `json:"track"` // fixer, maker, helper, writer
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       int    `json:"level"` // 1..3
}

// nextBadge: the next one on a track and how far there is to go (own profile).
type nextBadge struct {
	Track string `json:"track"`
	Name  string `json:"name"`
	Have  int32  `json:"have"`
	Need  int32  `json:"need"`
	What  string `json:"what"` // "repairs fixed"
}

type badgeLevel struct {
	at   int32
	name string
}

type badgeTrack struct {
	key, what, describe string
	count               func(profileStats) int32
	levels              [3]badgeLevel
}

var badgeTracks = []badgeTrack{
	{key: "fixer", what: "repairs fixed", describe: "%d repairs fixed",
		count:  func(s profileStats) int32 { return s.RepairsDone },
		levels: [3]badgeLevel{{1, "First fix"}, {10, "Fixer"}, {50, "Master fixer"}}},
	{key: "maker", what: "projects working", describe: "%d projects working",
		count:  func(s profileStats) int32 { return s.ProjectsWorking },
		levels: [3]badgeLevel{{1, "First build"}, {10, "Maker"}, {50, "Master maker"}}},
	{key: "helper", what: "answers that helped", describe: "%d answers that helped",
		count:  func(s profileStats) int32 { return s.Helped },
		levels: [3]badgeLevel{{1, "Helpful"}, {10, "Problem solver"}, {50, "Guru"}}},
	{key: "writer", what: "logbook entries", describe: "%d logbook entries",
		count:  func(s profileStats) int32 { return s.Entries },
		levels: [3]badgeLevel{{10, "Note taker"}, {100, "Chronicler"}, {500, "Historian"}}},
}

// badgesFor: the highest badge earned on each track, and the next to aim for.
func badgesFor(s profileStats) ([]badge, []nextBadge) {
	earned := []badge{}
	next := []nextBadge{}
	for _, t := range badgeTracks {
		n := t.count(s)
		level := 0
		for i, l := range t.levels {
			if n >= l.at {
				level = i + 1
			}
		}
		if level > 0 {
			l := t.levels[level-1]
			earned = append(earned, badge{
				Key: t.key + "-" + strconv.Itoa(level), Track: t.key, Name: l.name, Level: level,
				Description: plural(l.at, t.what) + " or more",
			})
		}
		if level < 3 {
			l := t.levels[level]
			next = append(next, nextBadge{Track: t.key, Name: l.name, Have: n, Need: l.at, What: t.what})
		}
	}
	return earned, next
}

// plural: "1 repairs fixed" reads badly; "1 repair fixed" needs a word list,
// so the number comes first with the plural noun only when it is not 1.
func plural(n int32, what string) string {
	if n == 1 {
		switch what {
		case "repairs fixed":
			return "1 repair fixed"
		case "projects working":
			return "1 project working"
		case "answers that helped":
			return "1 answer that helped"
		case "items":
			return "1 item"
		case "services":
			return "1 service"
		case "logbook entries":
			return "1 logbook entry"
		}
	}
	return strconv.Itoa(int(n)) + " " + what
}

func (s *Server) profileStats(ctx context.Context, userID, viewer int64) (profileStats, error) {
	r, err := s.q.ProfileStats(ctx, store.ProfileStatsParams{UserID: pgtype.Int8{Int64: userID, Valid: true}, Viewer: viewer})
	if err != nil {
		return profileStats{}, err
	}
	return profileStats(r), nil
}

// helpedCounts: for the people in a thread, how many of their answers helped.
func (s *Server) helpedCounts(ctx context.Context, ids []int64, viewer int64) (map[int64]int32, error) {
	out := map[int64]int32{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.HelpedCounts(ctx, store.HelpedCountsParams{UserIds: ids, Viewer: viewer})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.UserID] = r.Helped
	}
	return out, nil
}
