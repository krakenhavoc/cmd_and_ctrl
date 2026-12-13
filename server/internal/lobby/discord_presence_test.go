package lobby

// Tests for discord_presence.go (ADR 0213 §7, slice 6 of #3313): the
// bot's routes, the switch, who sees the Discord line, and deletion.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/presence"
)

func newDiscordPresenceStack(t *testing.T, on bool) presenceStack {
	t.Helper()
	s := newPresenceStackWith(t, func(c *Config) { c.DiscordPresence = on })
	s.pres.Discord.SetClock(func() time.Time { return *s.now })
	return s
}

func TestDiscordPresenceRoutesAreOffWithoutTheSwitch(t *testing.T) {
	s := newDiscordPresenceStack(t, false)
	admin := adminToken(t, s.srv)
	if code, _ := s.call(t, "GET", "/admin/discord-presence/subjects", admin, nil); code != http.StatusServiceUnavailable {
		t.Errorf("subjects with the switch off: %d, want 503", code)
	}
	if code, _ := s.call(t, "POST", "/admin/discord-presence", admin, map[string]any{"full": true}); code != http.StatusServiceUnavailable {
		t.Errorf("a batch with the switch off: %d, want 503", code)
	}
	if code, _ := s.call(t, "PUT", "/me/social", s.bobTok, map[string]bool{"discord_status": true}); code != http.StatusConflict {
		t.Errorf("turning Discord status on with the server's switch off: %d, want 409", code)
	}
	var comm communityResponse
	_ = json.Unmarshal([]byte(s.must(t, "GET", "/community", "", nil, http.StatusOK)), &comm)
	if comm.DiscordPresence {
		t.Error("GET /community says discord_presence with the switch off")
	}
}

func TestDiscordPresenceForwardedOnlyForOptedInAndShownToWhoMaySee(t *testing.T) {
	s := newDiscordPresenceStack(t, true)
	admin := adminToken(t, s.srv)

	var comm communityResponse
	_ = json.Unmarshal([]byte(s.must(t, "GET", "/community", "", nil, http.StatusOK)), &comm)
	if !comm.DiscordPresence {
		t.Fatal("GET /community does not say discord_presence with the switch on")
	}
	// The routes are the admin's.
	if code, _ := s.call(t, "GET", "/admin/discord-presence/subjects", s.aliceTok, nil); code != http.StatusForbidden {
		t.Errorf("a person reading the subjects: %d, want 403", code)
	}

	subjects := func() []string {
		var out discordSubjectsResponse
		_ = json.Unmarshal([]byte(s.must(t, "GET", "/admin/discord-presence/subjects", admin, nil, http.StatusOK)), &out)
		return out.DiscordIDs
	}
	if got := subjects(); len(got) != 0 {
		t.Fatalf("subjects before anyone opted in: %v", got)
	}
	raw := s.must(t, "PUT", "/me/social", s.bobTok, map[string]bool{"discord_status": true}, http.StatusOK)
	if !strings.Contains(raw, `"discord_status":true`) {
		t.Fatalf("PUT /me/social: %s", raw)
	}
	if got := subjects(); len(got) != 1 || got[0] != "d-bob" {
		t.Fatalf("subjects after Bob opted in: %v", got)
	}

	// A batch naming Bob and Carol (who did not opt in) stores Bob only;
	// an unknown status is dropped; the game name is cut.
	var stored discordPresenceResponse
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/admin/discord-presence", admin, map[string]any{
		"full": true,
		"presences": []map[string]string{
			{"discord_id": "d-bob", "status": "idle", "playing": strings.Repeat("x", 100)},
			{"discord_id": "d-carol", "status": "online"},
			{"discord_id": "d-alice", "status": "invisible"},
		},
	}, http.StatusOK)), &stored)
	if stored.Stored != 1 {
		t.Fatalf("stored %d, want 1 (Bob only)", stored.Stored)
	}
	if _, ok := s.pres.Discord.Get("d-carol"); ok {
		t.Fatal("a member who never opted in was stored")
	}

	// Alice is Bob's friend: she sees the line beside his C2 state.
	p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID)
	if p.State != PresenceOffline || p.Discord == nil || p.Discord.Status != "idle" || len([]rune(p.Discord.Playing)) != presence.MaxPlaying {
		t.Fatalf("Bob as Alice sees him: %+v %+v", p, p.Discord)
	}

	// Bob's setting hides him: no line either.
	s.must(t, "PUT", "/me/social", s.bobTok, map[string]string{"presence": "nobody"}, http.StatusOK)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.Discord != nil {
		t.Fatalf("a hidden presence carried a Discord line: %+v", p.Discord)
	}
	s.must(t, "PUT", "/me/social", s.bobTok, map[string]string{"presence": "friends"}, http.StatusOK)

	// Offline on Discord shows nothing; fifteen minutes without a refresh
	// forgets it.
	s.must(t, "POST", "/admin/discord-presence", admin, map[string]any{
		"presences": []map[string]string{{"discord_id": "d-bob", "status": "offline"}},
	}, http.StatusOK)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.Discord != nil {
		t.Fatalf("offline on Discord shows a line: %+v", p.Discord)
	}
	s.must(t, "POST", "/admin/discord-presence", admin, map[string]any{
		"presences": []map[string]string{{"discord_id": "d-bob", "status": "dnd"}},
	}, http.StatusOK)
	s.advance(presence.DiscordFor)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.Discord != nil {
		t.Fatalf("a status past fifteen minutes still shows: %+v", p.Discord)
	}

	// Turning the switch off takes Bob out of the subjects, and the next
	// batch stores nothing for him.
	s.must(t, "PUT", "/me/social", s.bobTok, map[string]bool{"discord_status": false}, http.StatusOK)
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/admin/discord-presence", admin, map[string]any{
		"presences": []map[string]string{{"discord_id": "d-bob", "status": "online"}},
	}, http.StatusOK)), &stored)
	if stored.Stored != 0 || len(subjects()) != 0 {
		t.Fatalf("after opting out: stored %d, subjects %v", stored.Stored, subjects())
	}
}

func TestDiscordPresenceBlocksHideItBothWays(t *testing.T) {
	s := newDiscordPresenceStack(t, true)
	admin := adminToken(t, s.srv)
	s.must(t, "PUT", "/me/social", s.bobTok, map[string]bool{"discord_status": true}, http.StatusOK)
	s.must(t, "POST", "/admin/discord-presence", admin, map[string]any{
		"presences": []map[string]string{{"discord_id": "d-bob", "status": "online"}},
	}, http.StatusOK)
	s.must(t, "PUT", "/me/blocks/"+s.bob.ID.String(), s.aliceTok, nil, http.StatusOK)
	got := s.poll(t, s.aliceTok, "1")
	for _, f := range got.Friends {
		if f.UserID == s.bob.ID.String() {
			t.Fatalf("a blocked person is still a friend: %+v", f)
		}
	}
	for _, m := range got.PlayedWith {
		if m.UserID == s.bob.ID && m.Presence != nil && m.Presence.Discord != nil {
			t.Fatalf("a blocked person's Discord line: %+v", m.Presence)
		}
	}
}

func TestDiscordStatusIsForgottenWithTheAccount(t *testing.T) {
	s := newDiscordPresenceStack(t, true)
	s.pres.Discord.Put(map[string]presence.DiscordStatus{"d-bob": {Status: "online"}}, false)
	s.pres.ForgetDiscord("d-bob")
	if _, ok := s.pres.Discord.Get("d-bob"); ok {
		t.Error("ForgetDiscord left the status")
	}
}
