package lobby

// Tests for seats saved for friends on a scheduled table (ADR 0215 slice
// 9, #3321): at scheduling and from the plan's page, only for a friend
// with no block either way; the friend sees it on GET /me/friends and on
// the plan, takes it with Reserve or declines it with Leave; the host
// takes it back; a block drops it; and the DM goes where it is wanted.

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
)

func (s *schedStack) friendsOf(t *testing.T, who podPerson) friendsResponse {
	t.Helper()
	code, raw := s.call(t, "GET", "/me/friends", who.tok, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /me/friends: %d %s", code, raw)
	}
	var out friendsResponse
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSavingSeatsForFriendsAtScheduling(t *testing.T) {
	dms := &fakeFriendDMs{}
	s := newSchedStack(t, func(c *Config) { c.FriendDMs = dms })
	s.befriend(t, s.ann, s.bea, s.cal)

	// Dee is not Ann's friend: refused, and nothing is made.
	code, raw := s.call(t, "POST", "/scheduled", s.ann.tok, map[string]any{
		"starts_at": s.now.Add(24 * time.Hour).UnixMilli(), "zone": "UTC", "players": 3,
		"friends": []string{s.dee.id.String()},
	})
	if code != http.StatusNotFound {
		t.Fatalf("a seat saved for a stranger: %d %s", code, raw)
	}
	// Too many friends for three players.
	code, raw = s.call(t, "POST", "/scheduled", s.ann.tok, map[string]any{
		"starts_at": s.now.Add(24 * time.Hour).UnixMilli(), "zone": "UTC", "players": 2,
		"friends": []string{s.bea.id.String(), s.cal.id.String()},
	})
	if code != http.StatusBadRequest {
		t.Fatalf("two friends at a two-player table: %d %s", code, raw)
	}

	v := s.schedule(t, s.ann, map[string]any{"players": 3, "friends": []string{s.bea.id.String()}})
	if v.OpenSeats != 1 || len(v.Saved) != 1 || v.Saved[0].DisplayName != "Bea" {
		t.Fatalf("the host's view: open %d, saved %+v", v.OpenSeats, v.Saved)
	}
	if got := dms.all(); len(got) != 1 || got[0].to != s.bea.id || got[0].kind != notify.SocialSavedSeat || got[0].from != "Ann" {
		t.Fatalf("DMs: %+v", got)
	}

	// Bea sees it in the drawer and on the plan; Cal does not.
	f := s.friendsOf(t, s.bea)
	if len(f.ScheduledInvites) != 1 || f.ScheduledInvites[0].ScheduleID != v.ID || f.ScheduledInvites[0].From.DisplayName != "Ann" {
		t.Fatalf("Bea's scheduled invites: %+v", f.ScheduledInvites)
	}
	if got := s.friendsOf(t, s.cal).ScheduledInvites; len(got) != 0 {
		t.Fatalf("Cal's scheduled invites: %+v", got)
	}
	_, raw = s.call(t, "GET", "/scheduled/"+v.ID, s.bea.tok, nil)
	if bv := s.view(t, raw); bv.You == nil || bv.You.State != stateSaved || len(bv.Saved) != 0 {
		t.Fatalf("Bea's view: %+v saved %+v", bv.You, bv.Saved)
	}

	// Cal and Dee reserve; Dee waits behind the saved seat.
	s.reserve(t, v.ID, s.cal, s.dee)
	if got := s.list(t, v.ID); got != "Ann:seat Cal:seat Dee:waiting" {
		t.Fatalf("list: %s", got)
	}
	// Bea takes it, ahead of both.
	s.reserve(t, v.ID, s.bea)
	if got := s.list(t, v.ID); got != "Ann:seat Bea:seat Cal:seat Dee:waiting" {
		t.Fatalf("after Bea took her seat: %s", got)
	}
	if got := s.friendsOf(t, s.bea).ScheduledInvites; len(got) != 0 {
		t.Fatalf("Bea's invites after taking it: %+v", got)
	}
}

func TestSavingASeatFromThePlanDecliningAndTakingBack(t *testing.T) {
	s := newSchedStack(t, nil)
	s.befriend(t, s.ann, s.bea, s.cal)
	v := s.schedule(t, s.ann, map[string]any{"players": 3})
	save := func(tok string, who podPerson) (int, string) {
		return s.call(t, "POST", "/scheduled/"+v.ID+"/saved", tok, map[string]any{"user_id": who.id.String()})
	}
	if code, raw := save(s.bea.tok, s.cal); code != http.StatusForbidden {
		t.Fatalf("a non-host saving a seat: %d %s", code, raw)
	}
	if code, raw := save(s.ann.tok, s.dee); code != http.StatusNotFound {
		t.Fatalf("a seat for a stranger: %d %s", code, raw)
	}
	if code, raw := save(s.ann.tok, s.bea); code != http.StatusOK {
		t.Fatalf("save Bea: %d %s", code, raw)
	}
	if code, raw := save(s.ann.tok, s.cal); code != http.StatusOK {
		t.Fatalf("save Cal: %d %s", code, raw)
	}
	s.reserve(t, v.ID, s.dee)
	// Bea declines with Leave: Dee moves up.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+v.ID+"/rsvp", s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("Bea declines: %d %s", code, raw)
	}
	if got := s.list(t, v.ID); got != "Ann:seat Dee:seat" {
		t.Fatalf("after Bea declined: %s", got)
	}
	// Ann takes Cal's back.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+v.ID+"/saved/"+s.cal.id.String(), s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("take back: %d %s", code, raw)
	}
	if p := s.plan(t, v.ID); p.Saved != 0 {
		t.Fatalf("saved after both went: %d", p.Saved)
	}
	if code, _ := s.call(t, "DELETE", "/scheduled/"+v.ID+"/saved/"+s.cal.id.String(), s.ann.tok, nil); code != http.StatusNotFound {
		t.Fatalf("taking back twice: %d", code)
	}
}

func TestABlockDropsASavedSeatBothWays(t *testing.T) {
	s := newSchedStack(t, nil)
	s.befriend(t, s.ann, s.bea, s.cal)
	v := s.schedule(t, s.ann, map[string]any{"players": 4,
		"friends": []string{s.bea.id.String(), s.cal.id.String()}})
	// Bea blocks Ann: Bea's saved seat goes, and Ann can't save another.
	if code, raw := s.call(t, "PUT", "/me/blocks/"+s.ann.id.String(), s.bea.tok, nil); code != http.StatusOK {
		t.Fatalf("block: %d %s", code, raw)
	}
	if p := s.plan(t, v.ID); p.Saved != 1 {
		t.Fatalf("saved after the block: %d, want Cal's only", p.Saved)
	}
	if code, _ := s.call(t, "POST", "/scheduled/"+v.ID+"/saved", s.ann.tok, map[string]any{"user_id": s.bea.id.String()}); code != http.StatusNotFound {
		t.Fatalf("saving a seat for someone who blocked you: %d", code)
	}
	// Ann unfriends Cal: Cal's goes too.
	if code, raw := s.call(t, "DELETE", "/me/friends/"+s.cal.id.String(), s.ann.tok, nil); code != http.StatusNoContent {
		t.Fatalf("unfriend: %d %s", code, raw)
	}
	if p := s.plan(t, v.ID); p.Saved != 0 {
		t.Fatalf("saved after the unfriend: %d", p.Saved)
	}
	if mine, err := s.cfg.Schedule.SavedFor(context.Background(), s.cal.id.String()); err != nil || len(mine) != 0 {
		t.Fatalf("Cal still has a saved seat: %d %v", len(mine), err)
	}
}
