package lobby

// Tests for moved_from (ADR 0215's amendment of 2026-12-27, #8877): the
// start before a move goes to the people who reserved, on the site or in
// Discord, or were saved a seat, before it, and to nobody else.

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// movedFrom is moved_from as who sees it on the plan's page, checked to
// be the same on their GET /scheduled.
func (s *schedStack) movedFrom(t *testing.T, plan string, who podPerson) int64 {
	t.Helper()
	code, raw := s.call(t, "GET", "/scheduled/"+plan, who.tok, nil)
	if code != http.StatusOK {
		t.Fatalf("GET plan: %d %s", code, raw)
	}
	page := s.view(t, raw).MovedFrom
	code, raw = s.call(t, "GET", "/scheduled", who.tok, nil)
	var all scheduledListResponse
	if err := json.Unmarshal([]byte(raw), &all); code != http.StatusOK || err != nil {
		t.Fatalf("GET /scheduled: %d %s", code, raw)
	}
	for _, p := range all.Plans {
		if p.ID == plan {
			if p.MovedFrom != page {
				t.Errorf("moved_from is %d on the plan and %d on the list", page, p.MovedFrom)
			}
			return page
		}
	}
	t.Fatalf("plan %s is not listed", plan)
	return 0
}

// patch is the host's PATCH, a minute later, with a minute after it.
func (s *schedStack) patch(t *testing.T, plan string, host podPerson, body map[string]any) scheduledView {
	t.Helper()
	s.set(s.now.Add(time.Minute))
	code, raw := s.call(t, "PATCH", "/scheduled/"+plan, host.tok, body)
	if code != http.StatusOK {
		t.Fatalf("PATCH: %d %s", code, raw)
	}
	s.set(s.now.Add(time.Minute))
	return s.view(t, raw)
}

func TestMovedFromGoesToThoseWhoReservedBeforeTheMove(t *testing.T) {
	s := newSchedStack(t, nil)
	p := s.schedule(t, s.ann, map[string]any{"players": 2})
	s.reserve(t, p.ID, s.bea, s.cal) // Cal waits

	// A change that keeps the start is no move.
	s.patch(t, p.ID, s.ann, map[string]any{"name": "Renamed", "length_minutes": 120, "lfg": true, "starts_at": p.StartsAt})
	if got := s.movedFrom(t, p.ID, s.bea); got != 0 {
		t.Errorf("after a rename: moved_from %d", got)
	}

	v := s.patch(t, p.ID, s.ann, map[string]any{"starts_at": p.StartsAt + time.Hour.Milliseconds()})
	if v.MovedFrom != 0 {
		t.Errorf("the host's own PATCH answers moved_from %d", v.MovedFrom)
	}
	s.reserve(t, p.ID, s.dee)
	for _, c := range []struct {
		name string
		who  podPerson
		want int64
	}{
		{"the host", s.ann, 0},
		{"a seat from before", s.bea, p.StartsAt},
		{"the waitlist from before", s.cal, p.StartsAt},
		{"a reservation since", s.dee, 0},
		{"a signed-in stranger", s.eve, 0},
	} {
		if got := s.movedFrom(t, p.ID, c.who); got != c.want {
			t.Errorf("%s: moved_from %d, want %d", c.name, got, c.want)
		}
	}
	if _, raw := s.call(t, "GET", "/scheduled/"+p.ID, "", nil); s.view(t, raw).MovedFrom != 0 {
		t.Errorf("a signed-out visitor sees the move: %s", raw)
	}

	// Reserving again keeps the place, so the note stays.
	s.reserve(t, p.ID, s.bea)
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("after reserving again: moved_from %d", got)
	}
	// Bea leaves: Cal moves up and keeps the note. Bea coming back has
	// reserved at the new time.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID+"/rsvp", s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("leave: %d %s", code, raw)
	}
	if got := s.list(t, p.ID); got != "Ann:seat Cal:seat Dee:waiting" {
		t.Fatalf("list: %s", got)
	}
	if got := s.movedFrom(t, p.ID, s.cal); got != p.StartsAt {
		t.Errorf("after moving up: moved_from %d", got)
	}
	s.reserve(t, p.ID, s.bea)
	if got := s.movedFrom(t, p.ID, s.bea); got != 0 {
		t.Errorf("after leaving and reserving since: moved_from %d", got)
	}
	// Someone the host removed is not told.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID+"/rsvps/d-cal", s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("remove: %d %s", code, raw)
	}
	if got := s.movedFrom(t, p.ID, s.cal); got != 0 {
		t.Errorf("a removed person: moved_from %d", got)
	}
}

func TestMovedFromEndsWhenTheDoorsOpenOrTheMoveIsUndone(t *testing.T) {
	s := newSchedStack(t, nil)
	p := s.schedule(t, s.ann, nil)
	s.reserve(t, p.ID, s.bea)
	later := p.StartsAt + time.Hour.Milliseconds()
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": later})
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": p.StartsAt})
	if got := s.movedFrom(t, p.ID, s.bea); got != 0 {
		t.Errorf("back at the first start: moved_from %d", got)
	}
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": later})
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("moved again: moved_from %d, want %d", got, p.StartsAt)
	}
	s.set(s.plan(t, p.ID).DoorsOpenAt())
	s.tick()
	if got := s.plan(t, p.ID); got.Status != schedule.StatusOpen {
		t.Fatalf("status %s", got.Status)
	}
	if got := s.movedFrom(t, p.ID, s.bea); got != 0 {
		t.Errorf("after the doors opened: moved_from %d", got)
	}
}

func TestMovedFromGoesToFriendsSavedASeatBeforeTheMove(t *testing.T) {
	s := newSchedStack(t, nil)
	s.befriend(t, s.ann, s.bea, s.cal)
	p := s.schedule(t, s.ann, map[string]any{"friends": []string{s.bea.id.String()}})
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": p.StartsAt + time.Hour.Milliseconds()})
	if code, raw := s.call(t, "POST", "/scheduled/"+p.ID+"/saved", s.ann.tok, map[string]any{"user_id": s.cal.id.String()}); code != http.StatusOK {
		t.Fatalf("save Cal: %d %s", code, raw)
	}
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("saved before the move: moved_from %d, want %d", got, p.StartsAt)
	}
	if got := s.movedFrom(t, p.ID, s.cal); got != 0 {
		t.Errorf("saved since the move: moved_from %d", got)
	}
	// Taking the seat keeps its date, and so the note.
	s.reserve(t, p.ID, s.bea, s.cal)
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("after taking the seat: moved_from %d, want %d", got, p.StartsAt)
	}
	if got := s.movedFrom(t, p.ID, s.cal); got != 0 {
		t.Errorf("after taking a seat saved since: moved_from %d", got)
	}
}

func TestMovedFromForInterestedInDiscord(t *testing.T) {
	s := newEventsStack(t)
	p, _ := s.scheduledWithEvent(t, nil)
	// The bot's route takes snowflakes, which the test accounts don't have,
	// so this goes in where that route does.
	discord := func(who string) {
		t.Helper()
		if _, _, out, err := s.cfg.Schedule.DiscordRSVP(t.Context(), s.now, p.ID, who, true, s.now, nil); err != nil || out != schedule.DiscordReserved {
			t.Fatalf("Interested by %s: %s %v", who, out, err)
		}
	}
	discord("d-bea")
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": p.StartsAt + time.Hour.Milliseconds()})
	discord("d-cal")
	// Interested again after the move keeps Bea's place, and her note.
	discord("d-bea")
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("Interested before the move: moved_from %d, want %d", got, p.StartsAt)
	}
	if got := s.movedFrom(t, p.ID, s.cal); got != 0 {
		t.Errorf("Interested since the move: moved_from %d", got)
	}
}

func TestMovedFromOnASeriesIsForThatOccurrenceOnly(t *testing.T) {
	s := newSchedStack(t, nil)
	p := s.schedule(t, s.ann, map[string]any{"every_weeks": 1})
	if code, raw := s.call(t, "PUT", "/scheduled/"+p.ID+"/regular", s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("every week: %d %s", code, raw)
	}
	s.patch(t, p.ID, s.ann, map[string]any{"starts_at": p.StartsAt + time.Hour.Milliseconds()})
	if got := s.movedFrom(t, p.ID, s.bea); got != p.StartsAt {
		t.Errorf("a regular on the moved occurrence: moved_from %d, want %d", got, p.StartsAt)
	}
	first := s.plan(t, p.ID)
	s.set(first.DoorsOpenAt())
	s.tick()
	next, ok := s.upcoming(t, first.SeriesID)
	if !ok {
		t.Fatal("no next occurrence")
	}
	if got := s.movedFrom(t, next.ID, s.bea); got != 0 {
		t.Errorf("the next occurrence, never moved: moved_from %d", got)
	}
	// The regular's row was made with the occurrence, so a move of it is
	// news to them.
	s.patch(t, next.ID, s.ann, map[string]any{"starts_at": next.StartsAt.Add(time.Hour).UnixMilli()})
	if got := s.movedFrom(t, next.ID, s.bea); got != next.StartsAt.UnixMilli() {
		t.Errorf("the next occurrence, moved: moved_from %d, want %d", got, next.StartsAt.UnixMilli())
	}
}
