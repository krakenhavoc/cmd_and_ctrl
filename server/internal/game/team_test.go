package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_test.go: the team seam (ADR 0248), one test per cited rule of the
// pinned CR (2026-09-25).

// newTwoHeadedGiantLobby seats `seats` players and turns the option on.
func newTwoHeadedGiantLobby(t *testing.T, seats int) *Game {
	t.Helper()
	g := NewGame()
	for i := range seats {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	return g
}

// newTwoHeadedGiantGame is a started four-seat Two-Headed Giant game with
// every hand kept.
func newTwoHeadedGiantGame(t *testing.T) *Game {
	t.Helper()
	g := newTwoHeadedGiantLobby(t, 4)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	keepAllFromStart(t, g)
	return g
}

func teamDamage(t *testing.T, g *Game, p *Player, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(uuid.New(), p.ID, n); err != nil {
			t.Fatalf("damage: %v", err)
		}
		g.runStateChecksLocked()
	})
}

func lives(g *Game) []int {
	out := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		out[i] = p.Life
	}
	return out
}

// CR 810.1: two teams of two. Start refuses any other table, and
// Archenemy beside it.
func TestTwoHeadedGiantStartRefusals(t *testing.T) {
	for _, n := range []int{2, 3} {
		g := newTwoHeadedGiantLobby(t, n)
		if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrTwoHeadedGiantSeats) {
			t.Errorf("%d seats: Start = %v, want ErrTwoHeadedGiantSeats", n, err)
		}
		if g.State != StateLobby {
			t.Errorf("%d seats: a refused Start moved the table to %s", n, g.State)
		}
	}
	g := newTwoHeadedGiantLobby(t, 4)
	seat := 1
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Archenemy: &seat}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrTwoHeadedGiantArchenemy) {
		t.Errorf("with archenemy: Start = %v, want ErrTwoHeadedGiantArchenemy", err)
	}
}

// CR 103.4a, 810.4: each team's shared life starts at 30. CR 805.1,
// 810.3: teammates sit together (seats 0-1 and 2-3).
func TestTwoHeadedGiantTeamsAndStartingLife(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	for i, p := range g.Seats {
		if want := i/2 + 1; p.Team != want {
			t.Errorf("seat %d is on team %d, want %d", i, p.Team, want)
		}
	}
	if got := lives(g); !slices.Equal(got, []int{30, 30, 30, 30}) {
		t.Errorf("life %v, want 30 on every seat", got)
	}
	if want := []TeamTotals{{ID: 1, Life: 30}, {ID: 2, Life: 30}}; !slices.Equal(g.Teams, want) {
		t.Errorf("teams %+v, want %+v", g.Teams, want)
	}
	if got := g.PrimaryPlayerLocked(2); got != g.Seats[2].ID {
		t.Errorf("team 2's primary player is %v, want seat 2 (CR 805.2)", got)
	}

	// The host's own starting life is a house rule the team takes.
	h := newTwoHeadedGiantLobby(t, 4)
	sixty := 60
	if err := h.UpdateSettings(uuid.Nil, SettingsPatch{StartingLife: &sixty}); err != nil {
		t.Fatal(err)
	}
	if err := h.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	if got := lives(h); !slices.Equal(got, []int{60, 60, 60, 60}) {
		t.Errorf("house-rule life %v, want 60", got)
	}

	// And the option is fixed once the game is active.
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{TwoHeadedGiant: &off}); !errors.Is(err, ErrTwoHeadedGiantLocked) {
		t.Errorf("turning it off mid-game = %v, want ErrTwoHeadedGiantLocked", err)
	}
}

// CR 102.3: a teammate is not an opponent. At a free-for-all table every
// other player is one.
func TestTeammatesAreNotOpponents(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	g.WithWriteLock(func() {
		if !g.AreTeammates(s[0].ID, s[1].ID) || g.IsOpponent(s[0].ID, s[1].ID) {
			t.Error("seats 0 and 1 should be teammates, not opponents")
		}
		if g.AreTeammates(s[1].ID, s[2].ID) || !g.IsOpponent(s[1].ID, s[2].ID) {
			t.Error("seats 1 and 2 should be opponents")
		}
		if g.IsOpponent(s[0].ID, s[0].ID) {
			t.Error("a player is not their own opponent")
		}
	})
	ffa := newFourPlayerActiveGame(t)
	ffa.WithWriteLock(func() {
		if ffa.TeamsInPlay() || ffa.AreTeammates(ffa.Seats[0].ID, ffa.Seats[1].ID) || !ffa.IsOpponent(ffa.Seats[0].ID, ffa.Seats[1].ID) {
			t.Error("a free-for-all table has no teams")
		}
	})
}

// CR 810.9: damage happens to each player, and the result is applied to
// the team's shared total (the Flame Rift example: 4 to each player is 8
// to each team). CR 810.9a: a player's life total is the team's.
func TestTwoHeadedGiantSharedLife(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[0], 4)
	if got := lives(g); !slices.Equal(got, []int{26, 26, 30, 30}) {
		t.Fatalf("after 4 to seat 0: %v, want [26 26 30 30]", got)
	}
	teamDamage(t, g, g.Seats[2], 4)
	teamDamage(t, g, g.Seats[3], 4)
	if got := lives(g); !slices.Equal(got, []int{26, 26, 22, 22}) {
		t.Errorf("after 4 to each of team 2: %v, want [26 26 22 22]", got)
	}
	if g.Teams[1].Life != 22 {
		t.Errorf("team 2's total %d, want 22", g.Teams[1].Life)
	}
}

// The sync folds every member's change since the last one: two
// teammates who each lost 3 leave the team 6 lower, and a second sync
// changes nothing.
func TestTeamSyncSumsEachMembersChange(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	g.WithWriteLock(func() {
		g.Seats[0].ChangeLife(-3)
		g.Seats[1].ChangeLife(-3)
		if !g.syncTeamTotalsLocked() {
			t.Error("the first sync changed nothing")
		}
		if g.syncTeamTotalsLocked() {
			t.Error("a second sync changed something")
		}
	})
	if got := lives(g); !slices.Equal(got, []int{24, 24, 30, 30}) {
		t.Errorf("%v, want [24 24 30 30]", got)
	}
}

// CR 810.10, 810.10a: poison is given to each player and shared by the
// team. CR 704.5c's ten is ignored; CR 704.6b, 810.8d: fifteen loses, and
// CR 810.8a: the whole team loses.
func TestTwoHeadedGiantSharedPoison(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	if err := g.AddPlayerCounter(s[0].ID, CounterPoison, 9); err != nil {
		t.Fatal(err)
	}
	if err := g.AddPlayerCounter(s[1].ID, CounterPoison, 5); err != nil {
		t.Fatal(err)
	}
	if s[0].Poison != 14 || s[1].Poison != 14 || s[1].Counters[CounterPoison] != 14 {
		t.Fatalf("team poison %d/%d, want 14 on both", s[0].Poison, s[1].Poison)
	}
	if s[0].Eliminated || s[1].Eliminated {
		t.Fatal("a team with 14 poison lost (CR 704.5c is ignored in Two-Headed Giant)")
	}
	if err := g.AddPlayerCounter(s[1].ID, CounterPoison, 1); err != nil {
		t.Fatal(err)
	}
	if !s[0].Eliminated || !s[1].Eliminated {
		t.Fatalf("a team with 15 poison is still in (eliminated %v/%v)", s[0].Eliminated, s[1].Eliminated)
	}
	if s[2].Eliminated || s[3].Eliminated {
		t.Error("the other team lost too")
	}
}

// CR 704.6a, 810.8c: a team at 0 life loses, and the other team wins
// together (CR 810.8a).
func TestTwoHeadedGiantTeamLosesAtZeroLife(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[2], 30)
	if !g.Seats[2].Eliminated || !g.Seats[3].Eliminated {
		t.Fatalf("team 2 at %d life is still in", g.Seats[2].Life)
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("game state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("winners %v, want seats 0 and 1", got)
	}
}

// CR 810.8b: a player who concedes takes their team out of the game.
func TestTwoHeadedGiantConcessionTakesTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	if !g.Seats[0].Eliminated {
		t.Error("the conceding player's teammate is still in")
	}
	if got := g.Outcome.WinnerSeatList(); g.State != StateEnded || !slices.Equal(got, []int{2, 3}) {
		t.Errorf("state %s winners %v, want ended with seats 2 and 3", g.State, got)
	}
}

// CR 903.10a: commander damage is dealt to a player, so it is tallied for
// that player (ADR 0248 §5), and reaching 21 loses that player the game,
// and with them the team (CR 810.8a).
func TestTwoHeadedGiantCommanderDamageIsPerPlayer(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	cmdr := uuid.New()
	g.WithWriteLock(func() {
		g.Seats[2].RecordCommanderDamage(cmdr, 20)
		g.Seats[3].RecordCommanderDamage(cmdr, 20)
		g.runStateChecksLocked()
	})
	if g.Seats[2].Eliminated || g.Seats[3].Eliminated {
		t.Fatal("20 from one commander to each teammate is not 21 to either")
	}
	g.WithWriteLock(func() {
		g.Seats[3].RecordCommanderDamage(cmdr, 1)
		g.runStateChecksLocked()
	})
	if !g.Seats[3].Eliminated || !g.Seats[2].Eliminated {
		t.Error("21 commander damage to seat 3 should take out team 2")
	}
	if g.Seats[3].LossCause != LossCommanderDamage {
		t.Errorf("loss cause %q, want commander damage", g.Seats[3].LossCause)
	}
}

// CR 810.8a: "If an effect says that a player can't lose the game, that
// player's team can't lose the game" (the Transcendence and Platinum
// Angel examples), and a player's "your opponents can't win" does not
// reach their teammate.
func TestTwoHeadedGiantGatesCoverTheTeam(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	s := g.Seats
	src := uuid.New()
	g.WithWriteLock(func() {
		d := g.UntilEndOfTurnDuration()
		g.GrantGameEndGateForEffect(s[0].ID, GameEndGate{Scope: GateYou, CantLose: true}, "Platinum Angel", src, d)
		g.GrantGameEndGateForEffect(s[0].ID, GameEndGate{Scope: GateOpponents, CantWin: true}, "Platinum Angel", src, d)
		if g.canLoseLocked(s[1], LossLife) {
			t.Error("the Angel's controller's teammate can lose")
		}
		if !g.canWinLocked(s[1]) {
			t.Error("the Angel stops its controller's teammate winning")
		}
		if g.canWinLocked(s[2]) || g.canWinLocked(s[3]) {
			t.Error("the opposing team can win through the Angel")
		}
	})
	teamDamage(t, g, s[1], 30)
	if s[0].Eliminated || s[1].Eliminated {
		t.Errorf("team 1 at %d life lost through its can't-lose gate", s[0].Life)
	}
}

// #522: the team state survives a snapshot round trip and a clone.
func TestTeamStateSurvivesASnapshotAndAClone(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teamDamage(t, g, g.Seats[0], 5)
	if err := g.AddPlayerCounter(g.Seats[3].ID, CounterPoison, 2); err != nil {
		t.Fatal(err)
	}
	state := func(g *Game) string {
		var teams []int
		for _, p := range g.Seats {
			teams = append(teams, p.Team)
		}
		return fmt.Sprintf("%v %v %+v %v", teams, lives(g), g.Teams, g.Settings.TwoHeadedGiant)
	}
	want := state(g)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got := state(r); got != want {
		t.Errorf("restored %s, want %s", got, want)
	}
	if got := state(g.Clone()); got != want {
		t.Errorf("cloned %s, want %s", got, want)
	}
	// And the restored game goes on sharing: 3 more to seat 1 is 22.
	teamDamage(t, r, r.Seats[1], 3)
	if got := lives(r); !slices.Equal(got, []int{22, 22, 30, 30}) {
		t.Errorf("restored game after 3 to seat 1: %v, want [22 22 30 30]", got)
	}
}

// A free-for-all table writes no team fields, so its snapshot is what it
// was (#522).
func TestFreeForAllSnapshotHasNoTeamFields(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var probe struct {
		Teams json.RawMessage `json:"teams"`
		Seats []map[string]json.RawMessage
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatal(err)
	}
	if probe.Teams != nil {
		t.Errorf("a free-for-all snapshot wrote teams: %s", probe.Teams)
	}
	for i, s := range probe.Seats {
		if _, ok := s["team"]; ok {
			t.Errorf("seat %d wrote a team", i)
		}
	}
}

// CR 727 on a Two-Headed Giant table: a restart is the same table, so the
// new game seats the same two teams, each with its shared life afresh
// (CR 810.4). Before em5 the new game had no teams at all.
func TestTwoHeadedGiantRestartKeepsTheTeams(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	teams := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		teams[p.ID] = p.Team
	}
	teamDamage(t, g, g.Seats[0], 5)
	g.WithWriteLock(func() { g.RestartTheGameForEffect(g.Seats[0].ID, uuid.Nil, nil) })
	g.SettleResolution()
	if g.State != StateActive || !g.MulligansOpen {
		t.Fatalf("state %s, mulligans %v: want a new game", g.State, g.MulligansOpen)
	}
	for _, p := range g.Seats {
		if p.Team == 0 || p.Team != teams[p.ID] {
			t.Errorf("%s: team %d, was %d", p.Name, p.Team, teams[p.ID])
		}
	}
	if len(g.Teams) != 2 {
		t.Fatalf("%d team totals, want 2", len(g.Teams))
	}
	for _, tt := range g.Teams {
		if tt.Life != g.Teams[0].Life || tt.Life <= 0 {
			t.Errorf("team %d starts the new game at %d life, team 1 at %d", tt.ID, tt.Life, g.Teams[0].Life)
		}
	}
}
