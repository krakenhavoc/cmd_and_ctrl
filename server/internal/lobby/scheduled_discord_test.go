package lobby

// Tests for scheduled_discord.go (ADR 0215 §5, slice 5 of #3321):
// Interested on a scheduled table's Discord event is a reservation. The
// bot's routes, the latest action winning, the REST reconcile, ban sync
// dropping reservations, a moderator's cancel in Discord, and a member
// with no account taking their held seat as a guest (Q5).

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// Discord members with no account.
const (
	noAccount1 = "400000000000000001"
	noAccount2 = "400000000000000002"
)

// interested is the bot's forward of one Interested click.
func (s *eventsStack) interested(t *testing.T, admin, event, who string, on bool) (int, string) {
	t.Helper()
	return s.call(t, "POST", "/admin/scheduled-events/"+event+"/rsvps", admin, map[string]any{
		"discord_id": who, "interested": on, "at": s.now.UnixMilli(),
	})
}

// scheduledWithEvent schedules a plan by Ann and makes its event.
func (s *eventsStack) scheduledWithEvent(t *testing.T, body map[string]any) (scheduledView, string) {
	t.Helper()
	p := s.schedule(t, s.ann, body)
	s.pass()
	ev := s.plan(t, p.ID).DiscordEventID
	if ev == "" {
		t.Fatal("no event")
	}
	return p, ev
}

// rows is a plan's list as "discordID:state:source".
func (s *eventsStack) rows(t *testing.T, plan string) []string {
	t.Helper()
	_, rs, err := s.cfg.Schedule.Get(context.Background(), plan)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, r := range rs {
		out = append(out, r.DiscordID+":"+string(r.State)+":"+string(r.Source))
	}
	return out
}

func TestInterestedInDiscordReservesASeat(t *testing.T) {
	s := newEventsStack(t)
	admin := adminToken(t, s.srv)
	p, ev := s.scheduledWithEvent(t, map[string]any{"players": 2})

	// Not ours: 404, and nothing changes.
	if code, _ := s.interested(t, admin, "123", noAccount1, true); code != http.StatusNotFound {
		t.Errorf("an event that is not ours: %d", code)
	}
	// Only an admin session (the bot's) may forward.
	if code, _ := s.interested(t, s.bea.tok, ev, noAccount1, true); code != http.StatusForbidden && code != http.StatusUnauthorized {
		t.Errorf("a player's session forwarded a click: %d", code)
	}

	// A member with no account takes the free seat; the next waits.
	code, raw := s.interested(t, admin, ev, noAccount1, true)
	if code != http.StatusOK {
		t.Fatalf("interested: %d %s", code, raw)
	}
	var out scheduledRSVPResponse
	_ = json.Unmarshal([]byte(raw), &out)
	if out.Outcome != schedule.DiscordReserved {
		t.Errorf("outcome = %q", out.Outcome)
	}
	s.set(s.now.Add(time.Second))
	s.interested(t, admin, ev, noAccount2, true)
	want := []string{"d-ann:seat:host", noAccount1 + ":seat:discord", noAccount2 + ":waiting:discord"}
	if got := s.rows(t, p.ID); !equalStrings(got, want) {
		t.Errorf("list = %v, want %v", got, want)
	}
	// The host sees where the reservation came from.
	if v := s.hostView(t, p.ID); len(v.List) < 2 || v.List[1].Source != string(schedule.SourceDiscord) {
		t.Errorf("host's list = %+v, want the second row marked as reserved in Discord", v.List)
	}

	// Removing Interested leaves; the waitlist moves up.
	s.set(s.now.Add(time.Second))
	s.interested(t, admin, ev, noAccount1, false)
	want = []string{"d-ann:seat:host", noAccount2 + ":seat:discord"}
	if got := s.rows(t, p.ID); !equalStrings(got, want) {
		t.Errorf("after a removal: %v, want %v", got, want)
	}

	// The host removes someone: their Interested is refused, silently.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID+"/rsvps/"+noAccount2, s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("remove: %d %s", code, raw)
	}
	_, raw = s.interested(t, admin, ev, noAccount2, true)
	_ = json.Unmarshal([]byte(raw), &out)
	if out.Outcome != schedule.DiscordRefused {
		t.Errorf("a removed person's Interested: %q", out.Outcome)
	}
}

func TestTheLatestActionWins(t *testing.T) {
	s := newEventsStack(t)
	p, _ := s.scheduledWithEvent(t, nil)
	ctx := context.Background()
	// Bea reserves on the site, then removes an old Interested heard
	// before it: the reservation stands.
	before := s.now
	s.set(s.now.Add(time.Minute))
	s.reserve(t, p.ID, s.bea)
	if _, _, out, err := s.cfg.Schedule.DiscordRSVP(ctx, s.now, p.ID, "d-bea", false, before, nil); err != nil || out != schedule.DiscordUnchanged {
		t.Errorf("an older removal: %q %v", out, err)
	}
	// A newer removal takes her off.
	s.set(s.now.Add(time.Minute))
	if _, _, out, _ := s.cfg.Schedule.DiscordRSVP(ctx, s.now, p.ID, "d-bea", false, s.now, nil); out != schedule.DiscordLeft {
		t.Errorf("a newer removal: %q", out)
	}
	// Interested after that re-reserves her, at the back, keyed to her account.
	s.reserve(t, p.ID, s.cal)
	s.set(s.now.Add(time.Minute))
	if _, rs, out, _ := s.cfg.Schedule.DiscordRSVP(ctx, s.now, p.ID, "d-bea", true, s.now, nil); out != schedule.DiscordReserved ||
		rs[len(rs)-1].DiscordID != "d-bea" || rs[len(rs)-1].UserID != s.bea.id.String() {
		t.Errorf("Interested again: %q %+v", out, rs)
	}
}

func TestTheReconcileFillsWhatTheGatewayMissed(t *testing.T) {
	s := newEventsStack(t)
	admin := adminToken(t, s.srv)
	p, ev := s.scheduledWithEvent(t, nil)
	// One click was forwarded; Discord's list has two more, and the
	// forwarded one is gone from it.
	s.interested(t, admin, ev, noAccount1, true)
	s.fake.mu.Lock()
	s.fake.interested[ev] = []string{noAccount2, "400000000000000003"}
	s.fake.mu.Unlock()
	s.mgr.interested = true

	s.set(s.now.Add(eventFullEvery))
	s.pass()
	want := []string{"d-ann:seat:host", noAccount2 + ":seat:discord", "400000000000000003:seat:discord"}
	if got := s.rows(t, p.ID); !equalStrings(got, want) {
		t.Errorf("after the reconcile: %v, want %v", got, want)
	}
	if d := s.fake.get(ev).Description; !containsAll(d, "Click Interested to reserve a seat.", "Seats: 1 of 3 open") {
		t.Errorf("the description did not follow:\n%s", d)
	}

	// Someone who left on the site is not put back while still Interested.
	s.fake.mu.Lock()
	s.fake.interested[ev] = append(s.fake.interested[ev], "d-bea")
	s.fake.mu.Unlock()
	s.reserve(t, p.ID, s.bea)
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID+"/rsvp", s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("leave: %d %s", code, raw)
	}
	s.set(s.now.Add(eventFullEvery))
	s.pass()
	for _, r := range s.rows(t, p.ID) {
		if strings.HasPrefix(r, "d-bea") {
			t.Errorf("the reconcile put back someone who left on the site: %v", s.rows(t, p.ID))
		}
	}
}

func TestBanSyncDropsReservations(t *testing.T) {
	s := newEventsStack(t)
	admin := adminToken(t, s.srv)
	p, ev := s.scheduledWithEvent(t, nil)
	s.interested(t, admin, ev, noAccount1, true)
	s.interested(t, admin, ev, noAccount2, true)
	for _, tc := range []struct {
		who, reason string
		gone        bool
	}{
		{noAccount1, "role_removed", false},
		{noAccount1, "banned", true},
		{noAccount2, "left", true},
	} {
		if code, raw := s.call(t, "POST", "/admin/discord-members/"+tc.who+"/revoke-sessions", admin,
			map[string]string{"reason": tc.reason}); code != http.StatusOK {
			t.Fatalf("ban sync %s: %d %s", tc.reason, code, raw)
		}
		found := false
		for _, r := range s.rows(t, p.ID) {
			if strings.HasPrefix(r, tc.who) {
				found = true
			}
		}
		if found == tc.gone {
			t.Errorf("%s: still on the list = %v, want %v", tc.reason, found, !tc.gone)
		}
	}
}

func TestACancelInDiscordCancelsThePlan(t *testing.T) {
	s := newEventsStack(t)
	admin := adminToken(t, s.srv)
	p, ev := s.scheduledWithEvent(t, nil)
	// An edit is put back by the next pass, which lists the events.
	code, raw := s.call(t, "POST", "/admin/scheduled-events/"+ev+"/discord-change", admin, map[string]any{"status": 1})
	if code != http.StatusOK || !containsAll(raw, "put_back") {
		t.Errorf("an edit: %d %s", code, raw)
	}
	if !s.mgr.forceFull {
		t.Error("an edit did not ask for a full pass")
	}
	code, raw = s.call(t, "POST", "/admin/scheduled-events/"+ev+"/discord-change", admin,
		map[string]any{"status": int(discord.EventCanceled)})
	if code != http.StatusOK || !containsAll(raw, "cancelled") {
		t.Fatalf("a cancel: %d %s", code, raw)
	}
	if got := s.plan(t, p.ID); got.Status != schedule.StatusCancelled || got.DiscordEventID != "" {
		t.Errorf("plan = %s, event %q", got.Status, got.DiscordEventID)
	}
}

func TestAMemberWithNoAccountTakesTheirSeatAsAGuest(t *testing.T) {
	s := newEventsStack(t)
	admin := adminToken(t, s.srv)
	p, ev := s.scheduledWithEvent(t, map[string]any{"players": 3})
	s.interested(t, admin, ev, noAccount1, true)
	plan := s.plan(t, p.ID)
	s.set(plan.DoorsOpenAt())
	s.tick()
	plan = s.plan(t, p.ID)
	gameID := uuid.MustParse(plan.GameID)

	// Someone else's Discord id holds nothing.
	if _, _, err := s.lobby.ClaimHeldSeatAsGuest(gameID, "Stranger", noAccount2); err != ErrNoHeldSeat {
		t.Errorf("a stranger's claim: %v", err)
	}
	meta, _, err := s.lobby.ClaimHeldSeatAsGuest(gameID, "Nadia", noAccount1)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if len(meta.Players) != 1 || meta.Players[0].DiscordID != "" || meta.Players[0].UserID != "" {
		t.Errorf("the guest seat carries an identity: %+v", meta.Players)
	}
	// The advance counts them seated, not lapsed, after the grace.
	s.set(plan.GraceEndsAt().Add(time.Minute))
	s.tick()
	for _, r := range s.rows(t, p.ID) {
		if r == noAccount1+":lapsed:discord" {
			t.Errorf("the guest's hold lapsed: %v", s.rows(t, p.ID))
		}
	}
}

func containsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}
