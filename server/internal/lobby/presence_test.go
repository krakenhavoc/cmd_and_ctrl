package lobby

// Tests for presence.go (ADR 0213 §4 to §6 and §8, slice 4 of #3313).

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/presence"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/users"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// fakeSockets is the hub's live sockets, as a test sets them.
type fakeSockets struct {
	mu sync.Mutex
	s  []ws.LiveSocket
}

func (f *fakeSockets) LiveSockets() []ws.LiveSocket {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ws.LiveSocket(nil), f.s...)
}

func (f *fakeSockets) set(s ...ws.LiveSocket) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.s = s
}

// presenceStack: Alice and Bob are friends and shared "Last week";
// Alice and Carol shared "Other" and are not friends.
type presenceStack struct {
	userStack
	sockets  *fakeSockets
	pres     *Presence
	now      *time.Time
	alice    users.User
	bob      users.User
	carol    users.User
	aliceTok string
	bobTok   string
	carolTok string
}

func newPresenceStack(t *testing.T) presenceStack {
	t.Helper()
	return newPresenceStackWith(t, nil)
}

// newPresenceStackWith is newPresenceStack with more of the Config set.
func newPresenceStackWith(t *testing.T, more func(*Config)) presenceStack {
	t.Helper()
	t.Setenv("CMDCTRL_DEV_RELAX_RATE_LIMITS", "1")
	now := time.Unix(1_800_000_000, 0)
	sockets := &fakeSockets{}
	pres := NewPresence()
	pres.Beats.SetClock(func() time.Time { return now })
	s := newUserStackWith(t, nil, func(c *Config) {
		c.LiveSockets = sockets
		c.Presence = pres
		c.Now = func() time.Time { return now }
		if more != nil {
			more(c)
		}
	})
	ps := presenceStack{userStack: s, sockets: sockets, pres: pres, now: &now}
	ps.alice = dmTarget(t, s, "d-alice", "Alice")
	ps.bob = dmTarget(t, s, "d-bob", "Bob")
	ps.carol = dmTarget(t, s, "d-carol", "Carol")
	ps.aliceTok = identityToken(t, s.auth, ps.alice.ID, "d-alice", "Alice")
	ps.bobTok = identityToken(t, s.auth, ps.bob.ID, "d-bob", "Bob")
	ps.carolTok = identityToken(t, s.auth, ps.carol.ID, "d-carol", "Carol")
	shareATable(t, s.lobby, "Last week", sitterOf(ps.alice, "d-alice", "Alice"), sitterOf(ps.bob, "d-bob", "Bob"))
	shareATable(t, s.lobby, "Other", sitterOf(ps.alice, "d-alice", "Alice"), sitterOf(ps.carol, "d-carol", "Carol"))
	ps.must(t, "POST", "/me/friends/requests", ps.aliceTok, map[string]string{"user_id": ps.bob.ID.String()}, http.StatusOK)
	ps.must(t, "POST", "/me/friends/requests/"+ps.alice.ID.String()+"/accept", ps.bobTok, nil, http.StatusOK)
	return ps
}

func (s presenceStack) call(t *testing.T, method, path, tok string, body any) (int, string) {
	t.Helper()
	resp := do(t, s.srv, method, path, tok, body)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

func (s presenceStack) must(t *testing.T, method, path, tok string, body any, want int) string {
	t.Helper()
	code, raw := s.call(t, method, path, tok, body)
	if code != want {
		t.Fatalf("%s %s: %d %s, want %d", method, path, code, raw, want)
	}
	return raw
}

func (s presenceStack) poll(t *testing.T, tok, visible string) friendsResponse {
	t.Helper()
	path := "/me/friends"
	if visible != "" {
		path += "?visible=" + visible
	}
	raw := s.must(t, "GET", path, tok, nil, http.StatusOK)
	var out friendsResponse
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (s presenceStack) advance(d time.Duration) { *s.now = s.now.Add(d) }

func friendPresence(t *testing.T, r friendsResponse, id uuid.UUID) PresenceView {
	t.Helper()
	for _, f := range r.Friends {
		if f.UserID == id.String() {
			if f.Presence == nil {
				t.Fatalf("friend %s has no presence", id)
			}
			return *f.Presence
		}
	}
	t.Fatalf("%s is not in the friends list: %+v", id, r.Friends)
	return PresenceView{}
}

func TestPresenceFromHeartbeats(t *testing.T) {
	s := newPresenceStack(t)

	got := s.poll(t, s.aliceTok, "1")
	if p := friendPresence(t, got, s.bob.ID); p.State != PresenceOffline || got.Online != 0 {
		t.Fatalf("Bob before any beat: %+v, online %d", p, got.Online)
	}
	// A poll with no visible= is not a beat.
	s.poll(t, s.bobTok, "")
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceOffline {
		t.Fatalf("a poll without visible= counted as a beat: %+v", p)
	}

	s.poll(t, s.bobTok, "1")
	got = s.poll(t, s.aliceTok, "1")
	if p := friendPresence(t, got, s.bob.ID); p.State != PresenceOnSite || p.Table != nil || got.Online != 1 {
		t.Fatalf("Bob after a visible beat: %+v, online %d", p, got.Online)
	}

	s.poll(t, s.bobTok, "0")
	s.advance(presence.VisibleFor + time.Second)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceIdle {
		t.Fatalf("Bob with only a hidden tab: %+v", p)
	}
	s.advance(presence.HiddenFor)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceOffline {
		t.Fatalf("Bob three minutes after his last beat: %+v", p)
	}

	if code, _ := s.call(t, "GET", "/me/friends?visible=maybe", s.aliceTok, nil); code != http.StatusBadRequest {
		t.Errorf("visible=maybe: %d, want 400", code)
	}

	// Deleting the account drops the heartbeats.
	s.poll(t, s.carolTok, "1")
	if s.pres.Beats.Seen(s.carol.ID.String()) != presence.OnSite {
		t.Fatal("Carol's beat was not recorded")
	}
	s.pres.Forget(s.carol.ID.String())
	if s.pres.Beats.Seen(s.carol.ID.String()) != presence.Gone {
		t.Fatal("Forget kept Carol's beat")
	}
}

func TestPresenceFollowsTheSettingAndBlocksHideItBothWays(t *testing.T) {
	s := newPresenceStack(t)
	s.poll(t, s.bobTok, "1")
	s.poll(t, s.carolTok, "1")
	s.poll(t, s.aliceTok, "1")

	// Carol is not Alice's friend: with the default setting her Played
	// with row carries no presence.
	got := s.poll(t, s.aliceTok, "1")
	if m, ok := mateByID(got.PlayedWith, s.carol.ID); !ok || m.Presence != nil {
		t.Fatalf("Carol's Played with row under the default: %+v %v", m, ok)
	}
	s.must(t, "PUT", "/me/social", s.carolTok, map[string]string{"presence": "played_with"}, http.StatusOK)
	got = s.poll(t, s.aliceTok, "1")
	if m, _ := mateByID(got.PlayedWith, s.carol.ID); m.Presence == nil || m.Presence.State != PresenceOnSite {
		t.Fatalf("Carol's row once she shows people she played with: %+v", m)
	}
	// Alice's own setting does not hide Carol from her: no reciprocity.
	s.must(t, "PUT", "/me/social", s.aliceTok, map[string]string{"presence": "nobody"}, http.StatusOK)
	got = s.poll(t, s.aliceTok, "1")
	if m, _ := mateByID(got.PlayedWith, s.carol.ID); m.Presence == nil {
		t.Fatal("hiding herself hid Carol from Alice")
	}
	// ...but Bob, her friend, now reads her as offline.
	if p := friendPresence(t, s.poll(t, s.bobTok, "1"), s.alice.ID); p.State != PresenceOffline {
		t.Fatalf("Alice with Nobody, as Bob sees her: %+v", p)
	}
	s.must(t, "PUT", "/me/social", s.aliceTok, map[string]string{"presence": "friends"}, http.StatusOK)
	if p := friendPresence(t, s.poll(t, s.bobTok, "1"), s.alice.ID); p.State != PresenceOnSite {
		t.Fatalf("Alice back on Friends, as Bob sees her: %+v", p)
	}

	// A block, either way, takes each out of the other's lists and so out
	// of their presence.
	s.must(t, "PUT", "/me/social", s.aliceTok, map[string]string{"presence": "played_with"}, http.StatusOK)
	s.must(t, "PUT", "/me/blocks/"+s.alice.ID.String(), s.carolTok, nil, http.StatusOK)
	got = s.poll(t, s.aliceTok, "1")
	if _, ok := mateByID(got.PlayedWith, s.carol.ID); ok {
		t.Error("Carol blocked Alice, and Alice still sees Carol's row")
	}
	got = s.poll(t, s.carolTok, "1")
	if _, ok := mateByID(got.PlayedWith, s.alice.ID); ok {
		t.Error("Carol blocked Alice, and Carol still sees Alice's row")
	}
	s.must(t, "PUT", "/me/blocks/"+s.bob.ID.String(), s.aliceTok, nil, http.StatusOK)
	if got := s.poll(t, s.bobTok, "1"); len(got.Friends) != 0 || got.Online != 0 {
		t.Errorf("Alice blocked Bob, and Bob still has her: %+v", got.Friends)
	}
	if code, _ := s.call(t, "POST", "/me/friends/"+s.alice.ID.String()+"/join", s.bobTok, nil); code != http.StatusConflict {
		t.Errorf("join through a block: %d, want 409", code)
	}
}

func TestPresenceAtATableAndJoinFromLFG(t *testing.T) {
	s := newPresenceStack(t)
	meta, err := s.lobby.CreateBy("FNM", s.carol.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, bobSeat, err := s.lobby.JoinAs(meta.ID, meta.InviteToken, "", DiscordIdentity{ID: "d-bob", Username: "bob", GlobalName: "Bob"}, s.bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	seat := ws.LiveSocket{GameID: meta.ID, PlayerID: bobSeat, UserID: s.bob.ID}

	s.sockets.set(seat)
	p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID)
	if p.State != PresenceInGame || p.Table == nil || p.Table.Name != "FNM" || p.Table.State != "lobby" ||
		p.Table.Seated != 1 || p.Table.Seats != 4 || p.Join {
		t.Fatalf("Bob seated at FNM: %+v %+v", p, p.Table)
	}
	if code, _ := s.call(t, "POST", "/me/friends/"+s.bob.ID.String()+"/join", s.aliceTok, nil); code != http.StatusConflict {
		t.Errorf("join a table not posted to #lfg: %d, want 409", code)
	}

	hidden := seat
	hidden.Hidden = true
	s.sockets.set(hidden)
	s.advance(2 * socketCopyEvery)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceAway || p.Table == nil {
		t.Fatalf("Bob's only seat socket hidden: %+v", p)
	}

	// Posted to #lfg with an empty seat: Join, and the route hands over
	// the table's link.
	s.lobby.mu.Lock()
	e := s.lobby.games[meta.ID]
	e.meta.LFG, e.meta.LFGStatus = true, LFGStatusPosted
	s.lobby.mu.Unlock()
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); !p.Join {
		t.Fatalf("Bob at a posted table: %+v", p)
	}
	raw := s.must(t, "POST", "/me/friends/"+s.bob.ID.String()+"/join", s.aliceTok, nil, http.StatusOK)
	var j joinFromPresenceResponse
	if err := json.Unmarshal([]byte(raw), &j); err != nil || j.GameID != meta.ID.String() || j.InviteToken != meta.InviteToken {
		t.Fatalf("join: %s %v", raw, err)
	}
	// Carol is not Bob's friend, and his setting is Friends.
	if code, _ := s.call(t, "POST", "/me/friends/"+s.bob.ID.String()+"/join", s.carolTok, nil); code != http.StatusConflict {
		t.Errorf("a non-friend joining from presence: %d, want 409", code)
	}

	// Watching, and an admin watching, who reads as on the site.
	s.sockets.set(ws.LiveSocket{GameID: meta.ID, UserID: s.bob.ID, ReadOnly: true})
	s.advance(2 * socketCopyEvery)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceWatching || p.Table == nil || p.Join {
		t.Fatalf("Bob spectating: %+v", p)
	}
	s.sockets.set(ws.LiveSocket{GameID: meta.ID, UserID: s.bob.ID, ReadOnly: true, Admin: true})
	s.advance(2 * socketCopyEvery)
	if p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID); p.State != PresenceOnSite || p.Table != nil {
		t.Fatalf("Bob watching as an admin: %+v", p)
	}
}

func TestPresenceOfPrefersAVisibleSeatAndHidesPractice(t *testing.T) {
	user := uuid.New()
	g1, g2, prac := uuid.New(), uuid.New(), uuid.New()
	s1, s2, s3 := uuid.New(), uuid.New(), uuid.New()
	owner := func(seat uuid.UUID) map[uuid.UUID]string { return map[uuid.UUID]string{seat: user.String()} }
	snap := presenceSnapshot{
		tables: map[uuid.UUID]presenceTable{
			g1:   {ID: g1, Name: "A", State: "active", Turn: 7, Seated: 4, Seats: 4, owner: owner(s1)},
			g2:   {ID: g2, Name: "B", State: "lobby", Seated: 2, Seats: 4, owner: owner(s2)},
			prac: {ID: prac, Name: "Practice", State: "active", Practice: true, owner: owner(s3)},
		},
		seen: map[string]presence.Seen{},
	}
	snap.byUser = map[uuid.UUID][]ws.LiveSocket{user: {
		{GameID: g1, PlayerID: s1, UserID: user, Hidden: true},
		{GameID: g2, PlayerID: s2, UserID: user},
	}}
	if p, id := snap.of(user); p.State != PresenceInGame || id != g2 || p.Table.Name != "B" {
		t.Errorf("a visible lobby seat beats a hidden game: %+v %v", p, id)
	}
	snap.byUser[user] = []ws.LiveSocket{{GameID: prac, PlayerID: s3, UserID: user}}
	if p, _ := snap.of(user); p.State != PresencePractice || p.Table != nil {
		t.Errorf("practice: %+v", p)
	}
	// A socket bound to a seat that is not the person's (a stand-in, or
	// another's seat) is not them at the table.
	snap.byUser[user] = []ws.LiveSocket{{GameID: g1, PlayerID: uuid.New(), UserID: user}}
	if p, _ := snap.of(user); p.State != PresenceOnSite {
		t.Errorf("a socket on someone else's seat: %+v", p)
	}
	snap.byUser[user] = nil
	snap.seen[user.String()] = presence.Idle
	if p, _ := snap.of(user); p.State != PresenceIdle {
		t.Errorf("idle beat only: %+v", p)
	}
}
