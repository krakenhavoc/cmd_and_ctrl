package lobby

// Tests for friend_invites.go and friend_grants.go (ADR 0213 §8, slice
// 5 of #3313): in-app invites, joining and watching by grant, asks, the
// host's friends settings, and the blocks that end them.

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// fakeFriendDMs records the "Friend requests and invites" DMs queued.
type fakeFriendDMs struct {
	mu   sync.Mutex
	sent []fakeFriendDM
}

type fakeFriendDM struct {
	to    uuid.UUID
	kind  notify.Social
	from  string
	table string
}

func (f *fakeFriendDMs) Friends(user uuid.UUID, kind notify.Social, from, table string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, fakeFriendDM{user, kind, from, table})
}

func (f *fakeFriendDMs) all() []fakeFriendDM {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeFriendDM(nil), f.sent...)
}

// inviteStack is presenceStack with Bob seated (and hosting) at "FNM",
// a table Carol created, and the DMs recorded.
type inviteStack struct {
	presenceStack
	dms     *fakeFriendDMs
	meta    GameMeta
	bobSeat uuid.UUID
	// bobSeatTok is Bob's seat session at FNM.
	bobSeatTok string
}

func newInviteStack(t *testing.T) inviteStack {
	t.Helper()
	dms := &fakeFriendDMs{}
	ps := newPresenceStackWith(t, func(c *Config) { c.FriendDMs = dms })
	meta, err := ps.lobby.CreateBy("FNM", ps.carol.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, bobSeat, err := ps.lobby.JoinAs(meta.ID, meta.InviteToken, "", DiscordIdentity{ID: "d-bob", Username: "bob", GlobalName: "Bob"}, ps.bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	tok, _, err := ps.auth.Issue(context.Background(), auth.Principal{
		Role: auth.RolePlayer, GameID: meta.ID, PlayerID: bobSeat, UserID: ps.bob.ID,
		DiscordID: "d-bob", DiscordGlobalName: "Bob", Name: "Bob",
	}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	ps.sockets.set(ws.LiveSocket{GameID: meta.ID, PlayerID: bobSeat, UserID: ps.bob.ID})
	// The setup's own friend request queued one; start from none.
	dms.mu.Lock()
	dms.sent = nil
	dms.mu.Unlock()
	return inviteStack{presenceStack: ps, dms: dms, meta: meta, bobSeat: bobSeat, bobSeatTok: tok}
}

func (s inviteStack) invite(t *testing.T, tok string, who uuid.UUID, kind GrantKind) (int, string) {
	t.Helper()
	return s.call(t, "POST", "/games/"+s.meta.ID.String()+"/invites/friend", tok,
		map[string]string{"user_id": who.String(), "kind": string(kind)})
}

func TestFriendInviteLetsAFriendTakeASeat(t *testing.T) {
	s := newInviteStack(t)
	path := "/games/" + s.meta.ID.String()

	// Bob, seated, invites Alice (a friend) from his identity session.
	if code, raw := s.invite(t, s.bobTok, s.alice.ID, GrantSeat); code != http.StatusOK {
		t.Fatalf("invite: %d %s", code, raw)
	}
	if dms := s.dms.all(); len(dms) != 1 || dms[0].to != s.alice.ID || dms[0].kind != notify.SocialInviteSeat ||
		dms[0].from != "Bob" || dms[0].table != "FNM" {
		t.Fatalf("DMs after the invite: %+v", dms)
	}
	got := s.poll(t, s.aliceTok, "1")
	if len(got.Invites) != 1 || got.Invites[0].GameID != s.meta.ID.String() || got.Invites[0].Kind != GrantSeat ||
		got.Invites[0].From.UserID != s.bob.ID.String() || got.Invites[0].Table == nil || got.Invites[0].Table.Name != "FNM" ||
		got.Invites[0].Expires-got.Invites[0].Since != GrantTTL.Milliseconds() {
		t.Fatalf("Alice's invites: %+v", got.Invites)
	}

	// Carol holds none: her join by grant is a wrong invite.
	if code, _ := s.call(t, "POST", path+"/join", s.carolTok, map[string]string{"via": "friend"}); code != http.StatusUnauthorized {
		t.Errorf("a join by grant with no grant: %d, want 401", code)
	}
	if code, _ := s.call(t, "POST", path+"/join", s.aliceTok, map[string]string{"via": "nope"}); code != http.StatusBadRequest {
		t.Errorf("an unknown via: %d, want 400", code)
	}

	raw := s.must(t, "POST", path+"/join", s.aliceTok, map[string]string{"via": "friend"}, http.StatusOK)
	var sess sessionResponse
	if err := json.Unmarshal([]byte(raw), &sess); err != nil || sess.PlayerID == uuid.Nil || sess.Game == nil ||
		sess.Game.InviteToken != "" {
		t.Fatalf("join by grant: %s %v", raw, err)
	}
	meta, _ := s.lobby.Get(s.meta.ID)
	if _, seated := seatOfUser(meta.Players, s.alice.ID); !seated {
		t.Fatal("Alice is not seated after joining by grant")
	}
	// The grant is used up, and an invite to someone already seated is
	// refused.
	if got := s.poll(t, s.aliceTok, "1"); len(got.Invites) != 0 {
		t.Errorf("the invite outlived the seat it bought: %+v", got.Invites)
	}
	if code, _ := s.invite(t, s.bobTok, s.alice.ID, GrantSeat); code != http.StatusConflict {
		t.Errorf("inviting someone already seated: %d, want 409", code)
	}
}

func TestFriendInviteRefusals(t *testing.T) {
	s := newInviteStack(t)
	dave := dmTarget(t, s.userStack, "d-dave", "Dave")
	daveTok := identityToken(t, s.auth, dave.ID, "d-dave", "Dave")

	// A stranger to Bob is a 404, the same words as nobody.
	if code, _ := s.invite(t, s.bobTok, dave.ID, GrantSeat); code != http.StatusNotFound {
		t.Errorf("inviting a stranger: %d, want 404", code)
	}
	// Dave does not sit at FNM and did not create it.
	if code, _ := s.call(t, "POST", "/games/"+s.meta.ID.String()+"/invites/friend", daveTok,
		map[string]string{"user_id": s.alice.ID.String()}); code != http.StatusForbidden {
		t.Errorf("inviting from a table you don't sit at: %d, want 403", code)
	}
	if code, _ := s.invite(t, s.bobTok, s.alice.ID, "sofa"); code != http.StatusBadRequest {
		t.Errorf("an unknown kind: %d, want 400", code)
	}

	// An invite, then a block, either way, ends it and refuses the next.
	s.must(t, "POST", "/games/"+s.meta.ID.String()+"/invites/friend", s.bobTok,
		map[string]string{"user_id": s.alice.ID.String()}, http.StatusOK)
	s.must(t, "PUT", "/me/blocks/"+s.bob.ID.String(), s.aliceTok, nil, http.StatusOK)
	if got := s.poll(t, s.aliceTok, "1"); len(got.Invites) != 0 {
		t.Errorf("an invite from someone Alice blocked: %+v", got.Invites)
	}
	if code, _ := s.call(t, "POST", "/games/"+s.meta.ID.String()+"/join", s.aliceTok, map[string]string{"via": "friend"}); code != http.StatusUnauthorized {
		t.Errorf("a join by a grant a block ended: %d, want 401", code)
	}
	if code, _ := s.invite(t, s.bobTok, s.alice.ID, GrantSeat); code != http.StatusNotFound {
		t.Errorf("inviting someone who blocked you: %d, want 404", code)
	}
}

func TestFriendInviteToWatchAndItsExpiry(t *testing.T) {
	s := newInviteStack(t)
	path := "/games/" + s.meta.ID.String()
	s.must(t, "POST", path+"/invites/friend", s.bobTok,
		map[string]string{"user_id": s.alice.ID.String(), "kind": "watch"}, http.StatusOK)
	// A seat grant is not a watch grant, nor the other way round.
	if code, _ := s.call(t, "POST", path+"/join", s.aliceTok, map[string]string{"via": "friend"}); code != http.StatusUnauthorized {
		t.Errorf("joining with a watch grant: %d, want 401", code)
	}
	s.advance(GrantTTL)
	if code, _ := s.call(t, "POST", path+"/spectate", s.aliceTok, map[string]string{"via": "friend"}); code != http.StatusUnauthorized {
		t.Errorf("watching on a grant past its 30 minutes: %d, want 401", code)
	}
	s.must(t, "POST", path+"/invites/friend", s.bobTok,
		map[string]string{"user_id": s.alice.ID.String(), "kind": "watch"}, http.StatusOK)
	raw := s.must(t, "POST", path+"/spectate", s.aliceTok, map[string]string{"via": "friend"}, http.StatusOK)
	var sess sessionResponse
	if err := json.Unmarshal([]byte(raw), &sess); err != nil || sess.Principal.Role != auth.RoleSpectator ||
		sess.Principal.UserID != s.alice.ID || sess.Game == nil || sess.Game.SpectatorInvite != "" {
		t.Fatalf("watch by grant: %s %v", raw, err)
	}
}

func TestDeclineAnInvite(t *testing.T) {
	s := newInviteStack(t)
	s.must(t, "POST", "/games/"+s.meta.ID.String()+"/invites/friend", s.bobTok,
		map[string]string{"user_id": s.alice.ID.String()}, http.StatusOK)
	s.must(t, "DELETE", "/me/friends/invites/"+s.meta.ID.String(), s.aliceTok, nil, http.StatusNoContent)
	if got := s.poll(t, s.aliceTok, "1"); len(got.Invites) != 0 {
		t.Errorf("a declined invite is still listed: %+v", got.Invites)
	}
}

func TestAskToJoinAndAskToWatch(t *testing.T) {
	s := newInviteStack(t)
	bob := s.bob.ID.String()

	p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID)
	if p.Join || p.Watch || !p.AskJoin || !p.AskWatch {
		t.Fatalf("Bob at a table with no friends settings: %+v", p)
	}
	// Carol is not Bob's friend: an ask reads like one not allowed.
	if code, _ := s.call(t, "POST", "/me/friends/"+bob+"/ask", s.carolTok, map[string]string{"kind": "seat"}); code != http.StatusConflict {
		t.Errorf("a non-friend asking: %d, want 409", code)
	}
	if code, _ := s.call(t, "POST", "/me/friends/"+bob+"/ask", s.aliceTok, map[string]string{}); code != http.StatusBadRequest {
		t.Errorf("an ask with no kind: %d, want 400", code)
	}

	raw := s.must(t, "POST", "/me/friends/"+bob+"/ask", s.aliceTok, map[string]string{"kind": "seat"}, http.StatusOK)
	if raw == "" || !json.Valid([]byte(raw)) {
		t.Fatal(raw)
	}
	var ar askResponse
	_ = json.Unmarshal([]byte(raw), &ar)
	if ar.Outcome != "sent" {
		t.Fatalf("first ask: %s", raw)
	}
	_ = json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/"+bob+"/ask", s.aliceTok, map[string]string{"kind": "seat"}, http.StatusOK)), &ar)
	if ar.Outcome != "pending" {
		t.Fatalf("the same ask again: %+v", ar)
	}
	if dms := s.dms.all(); len(dms) != 1 || dms[0].to != s.bob.ID || dms[0].kind != notify.SocialAskJoin {
		t.Fatalf("DMs after the ask: %+v", dms)
	}

	got := s.poll(t, s.bobTok, "1")
	if len(got.Asks) != 1 || got.Asks[0].UserID != s.alice.ID.String() || got.Asks[0].Kind != GrantSeat ||
		got.Asks[0].Table == nil || got.Asks[0].Table.Name != "FNM" {
		t.Fatalf("Bob's asks: %+v", got.Asks)
	}
	s.must(t, "POST", "/me/friends/asks/"+s.alice.ID.String()+"/accept", s.bobTok, nil, http.StatusOK)
	if got := s.poll(t, s.bobTok, "1"); len(got.Asks) != 0 {
		t.Errorf("an answered ask is still listed: %+v", got.Asks)
	}
	if got := s.poll(t, s.aliceTok, "1"); len(got.Invites) != 1 || got.Invites[0].Kind != GrantSeat {
		t.Fatalf("Alice's invites after Bob said yes: %+v", got.Invites)
	}
	if code, _ := s.call(t, "POST", "/me/friends/asks/"+s.alice.ID.String()+"/accept", s.bobTok, nil); code != http.StatusNotFound {
		t.Errorf("accepting an ask twice: %d, want 404", code)
	}

	// Ask to watch, ignored: silent, and gone.
	s.must(t, "POST", "/me/friends/"+bob+"/ask", s.aliceTok, map[string]string{"kind": "watch"}, http.StatusOK)
	s.must(t, "POST", "/me/friends/asks/"+s.alice.ID.String()+"/ignore", s.bobTok, nil, http.StatusNoContent)
	if got := s.poll(t, s.bobTok, "1"); len(got.Asks) != 0 {
		t.Errorf("an ignored ask is still listed: %+v", got.Asks)
	}
	// Asks run out after ten minutes.
	s.must(t, "POST", "/me/friends/"+bob+"/ask", s.aliceTok, map[string]string{"kind": "watch"}, http.StatusOK)
	s.advance(AskTTL)
	if got := s.poll(t, s.bobTok, "1"); len(got.Asks) != 0 {
		t.Errorf("an ask past ten minutes: %+v", got.Asks)
	}
}

func TestHostFriendsSettingsOpenJoinAndWatch(t *testing.T) {
	s := newInviteStack(t)
	path := "/games/" + s.meta.ID.String()
	bob := s.bob.ID.String()

	// Only the host (Bob's seat) may change them; Carol created the table
	// but is not seated.
	if code, _ := s.call(t, "PUT", path+"/friends", s.carolTok, map[string]bool{"join": true}); code != http.StatusForbidden {
		t.Errorf("a non-host changing the friends settings: %d, want 403", code)
	}
	if code, _ := s.call(t, "PUT", path+"/friends", s.bobSeatTok, map[string]any{}); code != http.StatusBadRequest {
		t.Errorf("naming no setting: %d, want 400", code)
	}
	raw := s.must(t, "PUT", path+"/friends", s.bobSeatTok, map[string]bool{"join": true, "watch": true}, http.StatusOK)
	var meta GameMeta
	if err := json.Unmarshal([]byte(raw), &meta); err != nil || !meta.FriendsJoin || !meta.FriendsWatch {
		t.Fatalf("PUT friends: %s %v", raw, err)
	}

	s.advance(2 * socketCopyEvery)
	p := friendPresence(t, s.poll(t, s.aliceTok, "1"), s.bob.ID)
	if !p.Join || !p.Watch || p.AskJoin || p.AskWatch {
		t.Fatalf("Bob at a table open to friends: %+v", p)
	}
	// Carol may see Bob only if his setting lets her; it does not, so a
	// watch from his presence is refused.
	if code, _ := s.call(t, "POST", "/me/friends/"+bob+"/watch", s.carolTok, nil); code != http.StatusConflict {
		t.Errorf("a non-friend watching from presence: %d, want 409", code)
	}

	var g grantJoinResponse
	if err := json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/"+bob+"/watch", s.aliceTok, nil, http.StatusOK)), &g); err != nil ||
		g.GameID != s.meta.ID.String() || g.Via != "friend" {
		t.Fatalf("watch from presence: %+v %v", g, err)
	}
	s.must(t, "POST", path+"/spectate", s.aliceTok, map[string]string{"via": "friend"}, http.StatusOK)

	// Join, with no #lfg post: a seat grant rather than a link.
	if err := json.Unmarshal([]byte(s.must(t, "POST", "/me/friends/"+bob+"/join", s.aliceTok, nil, http.StatusOK)), &g); err != nil ||
		g.GameID != s.meta.ID.String() || g.Via != "friend" {
		t.Fatalf("join from presence: %+v %v", g, err)
	}
	s.must(t, "POST", path+"/join", s.aliceTok, map[string]string{"via": "friend"}, http.StatusOK)

	// The setting survives a reload from the store.
	rec, _, err := s.lobby.store.LoadGame(context.Background(), s.meta.ID)
	if err == nil && (!rec.FriendsJoin || !rec.FriendsWatch) {
		t.Errorf("the stored row lost the friends settings: %+v", rec)
	}
}

func TestFriendRequestQueuesADM(t *testing.T) {
	s := newInviteStack(t)
	s.must(t, "POST", "/me/friends/requests", s.carolTok, map[string]string{"user_id": s.alice.ID.String()}, http.StatusOK)
	dms := s.dms.all()
	if len(dms) != 1 || dms[0].to != s.alice.ID || dms[0].kind != notify.SocialRequest || dms[0].from != "Carol" {
		t.Fatalf("DMs after a friend request: %+v", dms)
	}
	// Asking again is "pending", which sends nothing more.
	s.must(t, "POST", "/me/friends/requests", s.carolTok, map[string]string{"user_id": s.alice.ID.String()}, http.StatusOK)
	if n := len(s.dms.all()); n != 1 {
		t.Errorf("a repeated request queued another DM: %d", n)
	}
}

func TestPresenceForgetDropsGrantsAndAsks(t *testing.T) {
	g := newFriendGrants()
	now := time.Unix(1_800_000_000, 0)
	a, b, game := uuid.New(), uuid.New(), uuid.New()
	if err := g.grant(friendGrant{Game: game, Invitee: a, Inviter: b, Kind: GrantSeat, At: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.ask(friendAsk{From: b, To: a, Game: game, Kind: GrantWatch, At: now}); err != nil {
		t.Fatal(err)
	}
	g.forget(a)
	if len(g.invitesFor(a, now)) != 0 || len(g.asksTo(a, now)) != 0 {
		t.Error("forget left something naming the person")
	}
	// The caps hold.
	for i := 0; i < maxGrantsPerInviter; i++ {
		if err := g.grant(friendGrant{Game: game, Invitee: uuid.New(), Inviter: b, Kind: GrantSeat, At: now}); err != nil {
			t.Fatalf("grant %d: %v", i, err)
		}
	}
	if err := g.grant(friendGrant{Game: game, Invitee: uuid.New(), Inviter: b, Kind: GrantSeat, At: now}); err == nil {
		t.Error("a grant past the cap was taken")
	}
}
