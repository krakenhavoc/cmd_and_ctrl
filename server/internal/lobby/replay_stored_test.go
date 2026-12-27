package lobby

// replay_stored_test.go: a replay is served, and refused, by the same rules
// whether or not its table is in memory (#9027).

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// replayServer is one server process over dir, with the production session
// check, so a session refused only by it is refused here too.
type replayServer struct {
	l   *Lobby
	srv *httptest.Server
	a   auth.Authenticator
}

func newReplayServer(t *testing.T, dir string) *replayServer {
	t.Helper()
	l, _ := newDurableLobby(t, dir)
	a := auth.WithSeatCheck(newHMAC(t), l)
	srv := httptest.NewServer(Handler(Config{Lobby: l, Auth: a, AdminToken: "shared-admin-token", Log: quietLogger()}))
	t.Cleanup(srv.Close)
	return &replayServer{l: l, srv: srv, a: a}
}

func (s *replayServer) token(t *testing.T, p auth.Principal) string {
	t.Helper()
	tok, _, err := s.a.Issue(context.Background(), p, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func headStatus(t *testing.T, srv *httptest.Server, path, token string) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodHead, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

// replayTable is a started table with every kind of caller a replay can have.
type replayTable struct {
	id     uuid.UUID
	tokens map[string]string
	alice  uuid.UUID
	bob    uuid.UUID
}

func newReplayTable(t *testing.T, s *replayServer) *replayTable {
	t.Helper()
	l := s.l
	meta, err := l.Create("Kept replay")
	if err != nil {
		t.Fatal(err)
	}
	seat := map[string]uuid.UUID{}
	// Gone is taken off the table before the game starts.
	for _, n := range []string{"Alice", "Gone", "Bob", "Carol", "Dave"} {
		if n == "Dave" {
			if _, err := l.RemoveSeat(meta.ID, seat["Gone"]); err != nil {
				t.Fatal(err)
			}
		}
		if _, seat[n], err = l.Join(meta.ID, meta.InviteToken, n); err != nil {
			t.Fatalf("join %s: %v", n, err)
		}
	}

	users := map[string]uuid.UUID{"Alice": uuid.New(), "Dave": uuid.New(), "stranger": uuid.New()}
	for n, u := range users {
		if _, err := l.store.(*SQLStore).db.Exec(`INSERT INTO users (id, display_name, created_at, last_seen_at) VALUES (?, ?, 1, 1)`, u.String(), n); err != nil {
			t.Fatal(err)
		}
	}
	l.mu.Lock()
	e := l.games[meta.ID]
	for i := range e.meta.Players {
		p := &e.meta.Players[i]
		switch p.PlayerID {
		case seat["Alice"]:
			p.UserID = users["Alice"].String()
		case seat["Dave"]:
			// A bot's seat, which never makes its account a player.
			p.UserID, p.IsBot, p.BotTier = users["Dave"].String(), true, "heuristic"
		}
	}
	l.persistSeatsLocked(e)
	l.mu.Unlock()
	for _, n := range []string{"Alice", "Bob", "Carol", "Dave"} {
		if _, err := l.SetDeck(meta.ID, seat[n], "deck", fillerDeck(n, 30)); err != nil {
			t.Fatalf("SetDeck %s: %v", n, err)
		}
	}
	if _, err := l.Start(meta.ID); err != nil {
		t.Fatal(err)
	}
	finishOpeningRoll(t, l, meta.ID)
	if _, err := l.RemoveStartedSeat(meta.ID, seat["Carol"]); err != nil {
		t.Fatal(err)
	}
	removedSpec := uuid.New()
	if _, err := l.RemoveSpectator(meta.ID, ws.LiveSpectator{ID: removedSpec}, false); err != nil {
		t.Fatal(err)
	}

	player := func(n string) string {
		return s.token(t, auth.Principal{Role: auth.RolePlayer, GameID: meta.ID, PlayerID: seat[n], Name: n})
	}
	return &replayTable{id: meta.ID, alice: seat["Alice"], bob: seat["Bob"], tokens: map[string]string{
		"signed-in player": s.token(t, auth.Principal{Role: auth.RoleIdentified, UserID: users["Alice"]}),
		"signed-in player seated elsewhere": s.token(t, auth.Principal{
			Role: auth.RolePlayer, UserID: users["Alice"], GameID: uuid.New(), PlayerID: uuid.New(),
		}),
		"seat session":            player("Alice"),
		"guest seat session":      player("Bob"),
		"spectator":               s.token(t, auth.Principal{Role: auth.RoleSpectator, GameID: meta.ID, SpectatorID: uuid.New()}),
		"removed spectator":       s.token(t, auth.Principal{Role: auth.RoleSpectator, GameID: meta.ID, SpectatorID: removedSpec}),
		"removed in the lobby":    player("Gone"),
		"removed during the game": player("Carol"),
		"bot seat's account":      s.token(t, auth.Principal{Role: auth.RoleIdentified, UserID: users["Dave"]}),
		"stranger":                s.token(t, auth.Principal{Role: auth.RoleIdentified, UserID: users["stranger"]}),
		"guest seated elsewhere":  s.token(t, auth.Principal{Role: auth.RolePlayer, GameID: uuid.New(), PlayerID: uuid.New()}),
		"another table's watcher": s.token(t, auth.Principal{Role: auth.RoleSpectator, GameID: uuid.New(), SpectatorID: uuid.New()}),
		"signed out":              "",
		"admin":                   s.token(t, auth.Principal{Role: auth.RoleAdmin, Name: "root"}),
	}}
}

// finish plays the table to a recorded win for Alice.
func (rt *replayTable) finish(t *testing.T, l *Lobby) {
	t.Helper()
	room := l.RoomOf(rt.id)
	for _, p := range room.Game.Seats {
		if p.ID == rt.alice || p.Eliminated {
			continue
		}
		if _, _, err := room.ApplyExternal(func() error { return room.Game.Concede(p.ID) }); err != nil {
			t.Fatal(err)
		}
	}
	if meta, err := l.Get(rt.id); err != nil || meta.State != string(game.StateEnded) {
		t.Fatalf("the game did not end: %q, %v", meta.State, err)
	}
}

func (rt *replayTable) path() string { return "/games/" + rt.id.String() + "/replay" }

func (rt *replayTable) ask(t *testing.T, s *replayServer) map[string]authGetResult {
	t.Helper()
	out := map[string]authGetResult{}
	for who, tok := range rt.tokens {
		out[who] = doAuthGet(t, s.srv, rt.path(), tok)
		if head := headStatus(t, s.srv, rt.path(), tok); head != out[who].code {
			t.Errorf("%s: HEAD says %d and GET %d", who, head, out[who].code)
		}
	}
	return out
}

// reboot is a server over the same files that did not bring the table back.
func (rt *replayTable) reboot(t *testing.T, dir string) *replayServer {
	t.Helper()
	s := newReplayServer(t, dir)
	s.l.RestoreFromDisk(quietLogger())
	if s.l.RoomOf(rt.id) != nil {
		t.Fatal("the table came back; this test needs it out of memory")
	}
	return s
}

func dropRestorePoint(t *testing.T, dir string, id uuid.UUID) {
	t.Helper()
	if err := os.Remove(restorePointFor(dir, id)); err != nil {
		t.Fatal(err)
	}
}

func TestReplayIsTheSameInAndOutOfMemory(t *testing.T) {
	dir := t.TempDir()
	s := newReplayServer(t, dir)
	rt := newReplayTable(t, s)
	rt.finish(t, s.l)
	loaded := rt.ask(t, s)

	served := map[string]bool{
		"signed-in player": true, "signed-in player seated elsewhere": true, "seat session": true,
		"guest seat session": true, "spectator": true, "admin": true,
	}
	for who, got := range loaded {
		if (got.code == http.StatusOK) != served[who] {
			t.Errorf("in memory, %s: %d %s", who, got.code, snip(got.body))
		}
	}

	dropRestorePoint(t, dir, rt.id)
	s2 := rt.reboot(t, dir)
	check := func(t *testing.T) {
		t.Helper()
		for who, got := range rt.ask(t, s2) {
			want := loaded[who]
			if served[who] {
				if got != want {
					t.Errorf("%s: %d and %d bytes, in memory %d and %d bytes", who, got.code, len(got.body), want.code, len(want.body))
				}
				continue
			}
			// A removed seat's session is a 401 in memory (auth.WithSeatCheck)
			// and a 403 here. Either way it is refused.
			if got.code != http.StatusForbidden && got.code != http.StatusUnauthorized {
				t.Errorf("%s: %d %s, want a refusal", who, got.code, snip(got.body))
			}
		}
	}
	check(t)

	// The filter had something to hide, or the comparison proves nothing.
	bobsHand := func(who string) (n int) {
		for _, frame := range decodeReplay(t, loaded[who].body) {
			for _, seat := range frame.Game.Seats {
				if seat.ID == rt.bob.String() {
					n += len(seat.Hand.Cards)
				}
			}
		}
		return n
	}
	if bobsHand("admin") == 0 || bobsHand("guest seat session") == 0 {
		t.Fatal("Bob's hand is not in the replay")
	}
	for _, who := range []string{"signed-in player", "seat session", "spectator"} {
		if n := bobsHand(who); n != 0 {
			t.Errorf("%s: sees %d cards of Bob's hand", who, n)
		}
	}

	t.Run("compressed", func(t *testing.T) {
		plain := filepath.Join(dir, "replays", rt.id.String()+".jsonl")
		if _, _, err := replayfile.Compress(plain, func(swap func() error) error { return swap() }); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(plain); !os.IsNotExist(err) {
			t.Fatal("still stored plain")
		}
		check(t)
	})
	t.Run("archived", func(t *testing.T) {
		if _, err := s2.l.SetArchived(rt.id, true); err != nil {
			t.Fatal(err)
		}
		check(t)
	})
	t.Run("no file", func(t *testing.T) {
		if err := replayfile.Remove(filepath.Join(dir, "replays", rt.id.String()+".jsonl")); err != nil {
			t.Fatal(err)
		}
		for who, got := range rt.ask(t, s2) {
			if (got.code == http.StatusNoContent) != served[who] {
				t.Errorf("%s: %d", who, got.code)
			}
		}
	})
	t.Run("deleted table", func(t *testing.T) {
		if err := s2.l.Delete(rt.id); err != nil {
			t.Fatal(err)
		}
		// Even if the file had survived its table.
		if err := os.WriteFile(filepath.Join(dir, "replays", rt.id.String()+".jsonl"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		for who, got := range rt.ask(t, s2) {
			if got.code < 400 {
				t.Errorf("%s: %d after the table was deleted", who, got.code)
			}
		}
	})
	t.Run("ids that are not games", func(t *testing.T) {
		for _, id := range []string{uuid.Nil.String(), uuid.NewString(), "not-a-uuid", "..%2Freplays%2F" + rt.id.String()} {
			for who, tok := range rt.tokens {
				if got := doAuthGet(t, s2.srv, "/games/"+id+"/replay", tok); got.code < 400 {
					t.Errorf("%s, id %q: %d", who, id, got.code)
				}
			}
		}
	})
}

// A table that is out of memory without having been played to its end keeps
// its replay to itself, whatever its row says: only an admin reads it, as
// they could while it ran.
func TestReplayOfAnUnfinishedTableOutOfMemoryIsRefused(t *testing.T) {
	refused := func(t *testing.T, s *replayServer, rt *replayTable) {
		t.Helper()
		for who, got := range rt.ask(t, s) {
			if who == "admin" {
				if got.code != http.StatusOK {
					t.Errorf("admin: %d %s", got.code, snip(got.body))
				}
			} else if got.code != http.StatusForbidden && got.code != http.StatusUnauthorized {
				t.Errorf("%s: %d %s, want a refusal", who, got.code, snip(got.body))
			}
		}
	}

	t.Run("restore failed, and the row was closed as ended", func(t *testing.T) {
		dir := t.TempDir()
		s := newReplayServer(t, dir)
		rt := newReplayTable(t, s)
		dropRestorePoint(t, dir, rt.id)
		s2 := rt.reboot(t, dir)
		if rec := storedState(t, dir, rt.id); rec.State != string(game.StateEnded) {
			t.Fatalf("row state = %q, want ended", rec.State)
		}
		refused(t, s2, rt)
	})

	t.Run("not restored yet, and the row still says active", func(t *testing.T) {
		dir := t.TempDir()
		s := newReplayServer(t, dir)
		rt := newReplayTable(t, s)
		refused(t, newReplayServer(t, dir), rt)
	})

	// The result was recorded, the process died before the final restore
	// point was written, and the table has not been brought back: the older
	// file still can, with the game in play.
	t.Run("a restore point older than the ending", func(t *testing.T) {
		dir := t.TempDir()
		s := newReplayServer(t, dir)
		rt := newReplayTable(t, s)
		older, err := os.ReadFile(restorePointFor(dir, rt.id))
		if err != nil {
			t.Fatal(err)
		}
		rt.finish(t, s.l)
		s2 := newReplayServer(t, dir)
		if got := doAuthGet(t, s2.srv, rt.path(), rt.tokens["seat session"]); got.code != http.StatusOK {
			t.Fatalf("with the ended restore point on disk: %d %s", got.code, snip(got.body))
		}
		for name, raw := range map[string][]byte{"in play": older, "unreadable": []byte("{not json")} {
			if err := os.WriteFile(restorePointFor(dir, rt.id), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Log(name)
			refused(t, s2, rt)
		}
	})
}

// TestReplayHeadSendsNoBody: the client asks for the headers before it
// starts a download, so the answer must be the download's own.
func TestReplayHeadSendsNoBody(t *testing.T) {
	f := newReplayFixture(t)
	f.end(t)
	tok := f.session(t, auth.Principal{Role: auth.RolePlayer, GameID: f.gameID, PlayerID: f.alice})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodHead, f.path(), nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	Handler(Config{Lobby: f.lobby, Auth: f.auth}).ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Result().Body)
	if rec.Code != http.StatusOK || len(body) != 0 {
		t.Errorf("HEAD: %d with %d bytes read off the replay, want 200 and none", rec.Code, len(body))
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-ndjson" {
		t.Errorf("Content-Type = %q", ct)
	}
}
