package lobby

// seat_place_test.go: #9353, a team table's seats keep their places
// (seat_place.go). The seat number is the team at a Two-Headed Giant
// table and the team and the role at an Emperor table, so a removal and a
// rematch must not move anybody to another one.

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func teamOption(kind string) game.SettingsPatch {
	on := true
	switch kind {
	case "2hg":
		return game.SettingsPatch{TwoHeadedGiant: &on}
	case "emperor":
		return game.SettingsPatch{Emperor: &on}
	}
	return game.SettingsPatch{}
}

// plan is the table's seats as text, "Ana Bo _ Di": by seat number, "_"
// for an open one before the last player. It also holds the lobby's order
// to the engine's, whose seats have no gaps.
func (s *seatRemoveStack) plan(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var out, order []string
	for _, p := range mustGet(t, s.l, id).Players {
		for len(out) < p.Seat {
			out = append(out, "_")
		}
		if len(out) != p.Seat {
			t.Fatalf("%s holds seat %d, which is taken or out of order: %v", p.Name, p.Seat, out)
		}
		out = append(out, p.Name)
		order = append(order, p.Name)
	}
	var engine []string
	g := s.l.RoomOf(id).Game
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			if p.Seat != i {
				t.Errorf("engine seat %d numbered %d", i, p.Seat)
			}
			engine = append(engine, p.Name)
		}
	})
	if !slices.Equal(order, engine) {
		t.Errorf("lobby order %v, engine order %v", order, engine)
	}
	return strings.Join(out, " ")
}

func (s *seatRemoveStack) wantPlan(t *testing.T, id uuid.UUID, want, when string) {
	t.Helper()
	if got := s.plan(t, id); got != want {
		t.Fatalf("%s: seats %q, want %q", when, got, want)
	}
}

// teamTable seats names in order at a new table with kind's option on. A
// name starting with "Bot" is a bot.
func teamTable(t *testing.T, kind string, names ...string) *rematchTable {
	t.Helper()
	s := newSeatRemoveStack(t)
	pres := &fakePresence{}
	s.l.SetSeatPresence(pres)
	meta, err := s.l.CreateBy("Teams", uuid.Nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.l.UpdateSettings(meta.ID, uuid.Nil, teamOption(kind)); err != nil {
		t.Fatal(err)
	}
	rt := &rematchTable{s: s, meta: meta, seats: map[string]sessionResponse{}, pres: pres}
	for _, n := range names {
		rt.sit(t, n)
	}
	return rt
}

func (rt *rematchTable) sit(t *testing.T, name string) {
	t.Helper()
	if strings.HasPrefix(name, "Bot") {
		rt.addBot(t, rt.meta.ID, name)
		return
	}
	rt.seats[name] = joinAs(t, rt.s.srv, rt.meta, name)
	if _, err := rt.s.l.SetDeck(rt.meta.ID, rt.seats[name].PlayerID, name+"'s deck", botDeck(30)); err != nil {
		t.Fatal(err)
	}
	rt.pres.set(rt.seats[name].PlayerID, true)
}

func (rt *rematchTable) addBot(t *testing.T, id uuid.UUID, name string) {
	t.Helper()
	if _, _, err := rt.s.l.AddBot(id, name, "random", "mono-red", "Mono Red", botDeck(20)); err != nil {
		t.Fatal(err)
	}
}

func (rt *rematchTable) remove(t *testing.T, id uuid.UUID, name string) {
	t.Helper()
	for _, p := range mustGet(t, rt.s.l, id).Players {
		if p.Name != name {
			continue
		}
		var err error
		if p.IsBot {
			_, err = rt.s.l.RemoveBot(id, p.PlayerID)
		} else {
			_, err = rt.s.l.LeaveSeat(id, p.PlayerID)
		}
		if err != nil {
			t.Fatalf("remove %s: %v", name, err)
		}
		return
	}
	t.Fatalf("%s is not seated", name)
}

// play starts the table and ends it by conceding for loser.
func (rt *rematchTable) play(t *testing.T, losers ...string) {
	t.Helper()
	if _, err := rt.s.l.Start(rt.meta.ID); err != nil {
		t.Fatalf("Start: %v", err)
	}
	room := rt.s.l.RoomOf(rt.meta.ID)
	for _, p := range mustGet(t, rt.s.l, rt.meta.ID).Players {
		if !slices.Contains(losers, p.Name) {
			continue
		}
		if _, _, err := room.Apply(p.PlayerID, func() error { return room.Game.Concede(p.PlayerID) }); err != nil {
			t.Fatalf("%s concedes: %v", p.Name, err)
		}
	}
	if room.Game.CurrentState() != game.StateEnded {
		t.Fatalf("setup: state = %s, want ended", room.Game.CurrentState())
	}
}

func (rt *rematchTable) accept(t *testing.T, name string) {
	t.Helper()
	rt.s.wantStatus(t, rt.post(t, "/accept", rt.seats[name].Token), http.StatusOK)
}

func TestRemovingASeatKeepsTheOtherTeams(t *testing.T) {
	for _, tc := range []struct {
		kind, remove, after, joined string
		names                       []string
	}{
		{"2hg", "Bo", "Ana _ Cy Di", "Ana Eve Cy Di", []string{"Ana", "Bo", "Cy", "Di"}},
		{"2hg", "Bot 1", "Ana _ Cy Di", "Ana Eve Cy Di", []string{"Ana", "Bot 1", "Cy", "Di"}},
		{"2hg", "Ana", "_ Bo Cy Di", "Eve Bo Cy Di", []string{"Ana", "Bo", "Cy", "Di"}},
		{"emperor", "Bo", "Ana _ Cy Di Ed Flo", "Ana Eve Cy Di Ed Flo", []string{"Ana", "Bo", "Cy", "Di", "Ed", "Flo"}},
		// A free-for-all table closes up, as it always has.
		{"ffa", "Bo", "Ana Cy Di", "Ana Cy Di Eve", []string{"Ana", "Bo", "Cy", "Di"}},
		{"ffa", "Bot 1", "Ana Cy Di", "Ana Cy Di Eve", []string{"Ana", "Bot 1", "Cy", "Di"}},
	} {
		t.Run(tc.kind+" "+tc.remove, func(t *testing.T) {
			rt := teamTable(t, tc.kind, tc.names...)
			rt.remove(t, rt.meta.ID, tc.remove)
			rt.s.wantPlan(t, rt.meta.ID, tc.after, "after the removal")
			rt.sit(t, "Eve")
			rt.s.wantPlan(t, rt.meta.ID, tc.joined, "after the next join")
		})
	}
}

func TestATeamTableWithTwoOpenPlaces(t *testing.T) {
	rt := teamTable(t, "2hg", "Ana", "Bo", "Cy", "Di")
	id := rt.meta.ID
	rt.remove(t, id, "Bo")
	rt.remove(t, id, "Cy")
	rt.s.wantPlan(t, id, "Ana _ _ Di", "after two removals")

	// A swap changes places, gaps and all.
	if _, err := rt.s.l.SwapSeats(id, rt.seats["Ana"].PlayerID, rt.seats["Di"].PlayerID); err != nil {
		t.Fatal(err)
	}
	rt.s.wantPlan(t, id, "Di _ _ Ana", "after a swap")
	rt.sit(t, "Bot 1")
	rt.sit(t, "Eve")
	rt.s.wantPlan(t, id, "Di Bot 1 Eve Ana", "filled again")
	if _, err := rt.s.l.Start(id); err != nil {
		t.Fatalf("Start: %v", err)
	}
	g := rt.s.l.RoomOf(id).Game
	g.WithWriteLock(func() {
		for i, want := range []int{1, 1, 2, 2} {
			if g.Seats[i].Team != want {
				t.Errorf("%s is on team %d, want %d", g.Seats[i].Name, g.Seats[i].Team, want)
			}
		}
	})
}

// A table that stops being a team table closes up, so a free-for-all
// table never has a gap.
func TestTurningTeamsOffClosesTheGaps(t *testing.T) {
	rt := teamTable(t, "2hg", "Ana", "Bo", "Cy", "Di")
	id := rt.meta.ID
	rt.remove(t, id, "Bo")
	off := false
	if _, err := rt.s.l.UpdateSettings(id, uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &off}); err != nil {
		t.Fatal(err)
	}
	rt.s.wantPlan(t, id, "Ana Cy Di", "with teams off")
	rt.sit(t, "Eve")
	rt.s.wantPlan(t, id, "Ana Cy Di Eve", "after a join")

	// From six places to four: nobody is left outside the table.
	rt = teamTable(t, "emperor", "Ana", "Bo", "Cy", "Di", "Ed", "Flo")
	for _, n := range []string{"Bo", "Cy"} {
		rt.remove(t, rt.meta.ID, n)
	}
	rt.s.wantPlan(t, rt.meta.ID, "Ana _ _ Di Ed Flo", "after two removals")
	p := teamOption("2hg")
	p.Emperor = &off
	if _, err := rt.s.l.UpdateSettings(rt.meta.ID, uuid.Nil, p); err != nil {
		t.Fatal(err)
	}
	rt.s.wantPlan(t, rt.meta.ID, "Ana Di Ed Flo", "as a Two-Headed Giant table")
}

func TestAnOpenPlaceSurvivesARestart(t *testing.T) {
	dir := t.TempDir()
	l, _ := newDurableLobby(t, dir)
	meta, err := l.Create("Teams")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.UpdateSettings(meta.ID, uuid.Nil, teamOption("2hg")); err != nil {
		t.Fatal(err)
	}
	ids := map[string]uuid.UUID{}
	for _, n := range []string{"Ana", "Bo", "Cy", "Di"} {
		if _, ids[n], err = l.Join(meta.ID, meta.InviteToken, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := l.RemoveSeat(meta.ID, ids["Bo"]); err != nil {
		t.Fatal(err)
	}

	l2, _ := newDurableLobby(t, dir)
	if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
		t.Fatalf("restored %d games, want 1", n)
	}
	s := &seatRemoveStack{l: l2}
	s.wantPlan(t, meta.ID, "Ana _ Cy Di", "after the restart")
	if _, _, err := l2.Join(meta.ID, meta.InviteToken, "Eve"); err != nil {
		t.Fatal(err)
	}
	s.wantPlan(t, meta.ID, "Ana Eve Cy Di", "after a join")
}

func TestRematchKeepsTheTeams(t *testing.T) {
	for _, tc := range []struct {
		name, kind   string
		names, lose  []string
		accept       []string
		offered, end string
	}{
		{"accepted out of order", "2hg", []string{"Ana", "Bo", "Cy", "Di"}, []string{"Di"},
			[]string{"Cy", "Di", "Bo"}, "Ana", "Ana Bo Cy Di"},
		{"the host on the second team", "2hg", []string{"Bo", "Cy", "Di", "Ana"}, []string{"Bo"},
			[]string{"Di", "Cy"}, "_ _ _ Ana", "_ Cy Di Ana"},
		{"two bots", "2hg", []string{"Ana", "Bo", "Bot 1", "Bot 2"}, []string{"Bot 1"},
			[]string{"Bo"}, "Ana _ Bot 1 Bot 2", "Ana Bo Bot 1 Bot 2"},
		{"a bot on each team", "2hg", []string{"Ana", "Bot 1", "Bot 2", "Di"}, []string{"Di"},
			[]string{"Di"}, "Ana Bot 1 Bot 2", "Ana Bot 1 Bot 2 Di"},
		{"emperor", "emperor", []string{"Ana", "Bo", "Cy", "Bot 1", "Ed", "Flo"}, []string{"Ed"},
			[]string{"Flo", "Cy", "Ed", "Bo"}, "Ana _ _ Bot 1", "Ana Bo Cy Bot 1 Ed Flo"},
		// Free-for-all: the host, the bots, then as they accept.
		{"free-for-all", "ffa", []string{"Ana", "Bo", "Bot 1", "Di"}, []string{"Bo", "Bot 1", "Di"},
			[]string{"Di", "Bo"}, "Ana Bot 1", "Ana Bot 1 Di Bo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := teamTable(t, tc.kind, tc.names...)
			if _, err := rt.s.l.TransferHost(rt.meta.ID, rt.seats["Ana"].PlayerID); err != nil {
				t.Fatal(err)
			}
			rt.play(t, tc.lose...)
			next := rt.offer(t, "Ana").Game.ID
			rt.s.wantPlan(t, next, tc.offered, "as it is offered")
			for _, n := range tc.accept {
				rt.accept(t, n)
			}
			rt.s.wantPlan(t, next, tc.end, "after everyone accepted")
		})
	}
}

// Someone who declined leaves their place open. A bot the host adds takes
// it, not the place of someone who has not answered yet.
func TestRematchPlacesOfThoseWhoDoNotCome(t *testing.T) {
	rt := teamTable(t, "2hg", "Ana", "Bo", "Cy", "Di")
	rt.play(t, "Di")
	next := rt.offer(t, "Ana").Game.ID
	rt.s.wantStatus(t, rt.post(t, "/leave", rt.seats["Cy"].Token), http.StatusNoContent)
	rt.addBot(t, next, "Bot 1")
	rt.s.wantPlan(t, next, "Ana _ Bot 1", "a bot for Cy, who declined")
	rt.accept(t, "Di")
	rt.accept(t, "Bo")
	rt.s.wantPlan(t, next, "Ana Bo Bot 1 Di", "everyone else back in place")

	// With only awaited places open the bot takes one, and its person
	// takes what is left.
	rt = teamTable(t, "2hg", "Ana", "Bo", "Cy", "Di")
	rt.play(t, "Di")
	next = rt.offer(t, "Ana").Game.ID
	rt.addBot(t, next, "Bot 1")
	rt.s.wantPlan(t, next, "Ana Bot 1", "a bot in Bo's place")
	rt.accept(t, "Di")
	rt.accept(t, "Bo")
	rt.s.wantPlan(t, next, "Ana Bot 1 Bo Di", "Bo takes the open place")
}
