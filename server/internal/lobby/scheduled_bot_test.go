package lobby

// Tests for /c2-schedule's server half (ADR 0215 §2, slice 7): the bot's
// admin session acting as a Discord member on the /scheduled routes,
// held to that member's account and caps (gap 4).

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestTheBotSchedulesAsTheMember(t *testing.T) {
	s := newSchedStack(t, nil)
	admin := adminToken(t, s.srv)
	const fay = "500000000000000001"
	u := dmTarget(t, s.userStack, fay, "Fay")
	as := "?as_discord_id=" + fay
	body := func(zone string, ahead time.Duration) map[string]any {
		return map[string]any{"name": "Bot pod", "starts_at": s.now.Add(ahead).UnixMilli(), "zone": zone}
	}

	// A Discord member with no account is refused.
	if code, raw := s.call(t, "POST", "/scheduled?as_discord_id=500000000000000099", admin, body("UTC", 24*time.Hour)); code != http.StatusForbidden {
		t.Errorf("no account: %d %s", code, raw)
	}
	// Fay schedules through the bot: she is the host.
	code, raw := s.call(t, "POST", "/scheduled"+as, admin, body("Asia/Tokyo", 24*time.Hour))
	if code != http.StatusCreated {
		t.Fatalf("schedule: %d %s", code, raw)
	}
	v := s.view(t, raw)
	if v.Host != "Fay" || !v.IsHost {
		t.Errorf("plan = %+v, want Fay hosting", v)
	}
	if got := s.plan(t, v.ID); got.HostUserID != u.ID.String() {
		t.Errorf("host = %s, want Fay", got.HostUserID)
	}
	// Her caps are her own: three upcoming plans.
	for n := 2; n <= 3; n++ {
		if code, raw := s.call(t, "POST", "/scheduled"+as, admin, body("Asia/Tokyo", time.Duration(24+n)*time.Hour)); code != http.StatusCreated {
			t.Fatalf("plan %d: %d %s", n, code, raw)
		}
	}
	if code, _ := s.call(t, "POST", "/scheduled"+as, admin, body("UTC", 30*time.Hour)); code != http.StatusConflict {
		t.Errorf("a fourth plan: %d, want 409", code)
	}

	// Her list remembers her zone.
	code, raw = s.call(t, "GET", "/scheduled"+as, admin, nil)
	var list scheduledListResponse
	_ = json.Unmarshal([]byte(raw), &list)
	if code != http.StatusOK || list.LastZone != "Asia/Tokyo" {
		t.Errorf("list: %d last_zone %q", code, list.LastZone)
	}
	// The bot's own view (/c2-games): every plan, no names.
	code, raw = s.call(t, "GET", "/scheduled", admin, nil)
	var own scheduledListResponse
	_ = json.Unmarshal([]byte(raw), &own)
	if code != http.StatusOK || len(own.Plans) != 3 || own.Plans[0].IsHost || own.LastZone != "" {
		t.Errorf("the bot's own list: %d %s", code, raw)
	}

	// Acting as Fay, the bot cancels only Fay's plans.
	ann := s.schedule(t, s.ann, nil)
	if code, _ := s.call(t, "DELETE", "/scheduled/"+ann.ID+as, admin, nil); code != http.StatusForbidden {
		t.Errorf("cancelling Ann's plan as Fay: %d, want 403", code)
	}
	if code, raw := s.call(t, "DELETE", "/scheduled/"+v.ID+as, admin, nil); code != http.StatusOK {
		t.Errorf("cancelling her own: %d %s", code, raw)
	}
}
