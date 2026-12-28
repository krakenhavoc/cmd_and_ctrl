package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// star_test.go: the Star variant (ADR 0252), one test per rule its §§1–3
// build. Star is not in the CR; where a test leans on the pinned text
// (CR 2026-09-25) it says which rule.

// newStarLobby seats `seats` players with the option on.
func newStarLobby(t *testing.T, seats int) *Game {
	t.Helper()
	g := NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Star: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	for i := range seats {
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), buildTestDeck(fmt.Sprintf("Commander %d", i+1))); err != nil {
			t.Fatalf("AddPlayer %d: %v", i+1, err)
		}
	}
	return g
}

// newStarGame is a started five-seat Star game with every hand kept.
func newStarGame(t *testing.T) *Game {
	t.Helper()
	g := newStarLobby(t, StarSeats)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	keepAllFromStart(t, g)
	return g
}

// ADR 0252 §1: five seats with the option on, exactly five to start, and
// never beside another variant that seats the table (CR 800.2).
func TestStarStartRefusals(t *testing.T) {
	g := newStarLobby(t, 4)
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrStarSeats) {
		t.Errorf("4 seats: Start = %v, want ErrStarSeats", err)
	}
	if g.State != StateLobby {
		t.Errorf("a refused Start moved the table to %s", g.State)
	}
	if got := g.SeatCap(); got != StarSeats {
		t.Errorf("SeatCap %d, want %d", got, StarSeats)
	}
	if _, err := g.AddPlayer("P5", buildTestDeck("Commander 5")); err != nil {
		t.Fatalf("fifth seat: %v", err)
	}
	if _, err := g.AddPlayer("P6", buildTestDeck("Commander 6")); !errors.Is(err, ErrGameFull) {
		t.Errorf("sixth seat = %v, want ErrGameFull", err)
	}
	off := false
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Star: &off}); !errors.Is(err, ErrFormatSeats) {
		t.Errorf("turning Star off with five seated = %v, want ErrFormatSeats", err)
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Emperor: &on}); !errors.Is(err, ErrStarVariant) {
		t.Errorf("Emperor beside Star = %v, want ErrStarVariant", err)
	}
	tw := NewGame()
	if err := tw.UpdateSettings(uuid.Nil, SettingsPatch{Star: &on, TwoHeadedGiant: &on}); !errors.Is(err, ErrStarVariant) {
		t.Errorf("Star with Two-Headed Giant = %v, want ErrStarVariant", err)
	}
	// A table saved with both on (#9355) is refused at Start.
	if err := tw.UpdateSettings(uuid.Nil, SettingsPatch{Star: &on}); err != nil {
		t.Fatal(err)
	}
	tw.Settings.TwoHeadedGiant = true
	for i := range StarSeats {
		if _, err := tw.AddPlayer(fmt.Sprintf("Q%d", i), buildTestDeck("C")); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Start(rand.New(rand.NewPCG(1, 2))); !errors.Is(err, ErrStarVariant) {
		t.Errorf("Star beside Two-Headed Giant: Start = %v, want ErrStarVariant", err)
	}
	duel := NewGame()
	f := FormatStandard
	if err := duel.UpdateSettings(uuid.Nil, SettingsPatch{Format: &f, Star: &on}); !errors.Is(err, ErrStarFormat) {
		t.Errorf("Star in a two-seat format = %v, want ErrStarFormat", err)
	}

	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatalf("five seats: Start = %v", err)
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Star: &off}); !errors.Is(err, ErrStarLocked) {
		t.Errorf("Star off after Start = %v, want ErrStarLocked", err)
	}
}

// ADR 0252 §2: each seat's enemies are the two not beside it, and Star
// is not a team game: every other player is an opponent (CR 102.3
// defines teams only for a game between teams), and an ally may be
// attacked.
func TestStarEnemiesAreTheTwoNotBesideYou(t *testing.T) {
	g := newStarGame(t)
	g.WithWriteLock(func() {
		for s := range StarSeats {
			p := g.Seats[s]
			var got []int
			for _, q := range g.StarEnemiesLocked(p) {
				got = append(got, q.Seat)
			}
			want := []int{(s + 2) % 5, (s + 3) % 5}
			if !slices.Equal(got, want) {
				t.Errorf("seat %d enemies %v, want %v", s, got, want)
			}
			for _, a := range []int{(s + 1) % 5, (s + 4) % 5} {
				if g.IsStarEnemy(p.ID, g.Seats[a].ID) {
					t.Errorf("seat %d's neighbour %d is an enemy", s, a)
				}
				if !g.IsOpponent(p.ID, g.Seats[a].ID) {
					t.Errorf("seat %d's ally %d is not an opponent", s, a)
				}
			}
			if p.Team != 0 {
				t.Errorf("seat %d on team %d", s, p.Team)
			}
		}
		if g.TeamsInPlay() {
			t.Error("a Star table has teams")
		}
	})
	g.WithWriteLock(func() {
		ally := g.Seats[1].ID
		if err := g.canAttackTargetLocked(g.Seats[0].ID, ally); err != nil {
			t.Errorf("seat 0 may not attack its ally: %v", err)
		}
	})
	ffa := newFourPlayerActiveGame(t)
	if ffa.StarEnemiesLocked(ffa.Seats[0]) != nil || ffa.IsStarEnemy(ffa.Seats[0].ID, ffa.Seats[2].ID) {
		t.Error("a free-for-all table has Star enemies")
	}
}

// ADR 0252 §3: a player whose two enemies have both left wins at once,
// whoever took them out, and the game ends with the final board kept
// (ADR 0060 Decision 5).
func TestStarWinWhenBothEnemiesAreOut(t *testing.T) {
	g := newStarGame(t)
	// Seat 0's enemies are 2 and 3. Seat 2 concedes: nobody's pair is
	// complete (seat 0 and seat 4 each have one enemy out).
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive {
		t.Fatalf("ended after one departure: %+v", g.Outcome)
	}
	// Seat 3 loses to damage dealt by its own ally, seat 4; who did it
	// doesn't matter.
	var keep uuid.UUID
	g.WithWriteLock(func() { keep = pushReadyAttackerForTest(g, g.Seats[3].ID, "Seat 3's Bear", 2) })
	teamDamage(t, g, g.Seats[3], 40)
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	want := GameOutcome{Kind: OutcomeWin, Winner: g.Seats[0].ID, Cause: OutcomeCauseStarEnemiesOut}
	if *g.Outcome != want {
		t.Errorf("outcome %+v, want %+v", *g.Outcome, want)
	}
	if findBattlefieldCard(g, keep) == nil {
		t.Error("the departure that ended the game stripped the final board")
	}
}

// ADR 0252 §2: enemies are fixed by the starting seats. With seat 1
// out, seat 0's neighbours in play are 4 and 2, but its enemies are
// still 2 and 3, and seat 1 leaving counts for nobody but seats 3 and 4.
func TestStarEnemiesStayFixedWhenAPlayerLeaves(t *testing.T) {
	g := newStarGame(t)
	if err := g.Concede(g.Seats[1].ID); err != nil {
		t.Fatal(err)
	}
	if got := g.StarEnemyIDsLocked(g.Seats[0]); !slices.Equal(got, []string{g.Seats[2].ID.String(), g.Seats[3].ID.String()}) {
		t.Errorf("seat 0's enemies after seat 1 left: %v", got)
	}
	// Seat 4: enemies 1 and 2. Seat 2 leaving completes seat 4's pair.
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Winner != g.Seats[4].ID {
		t.Fatalf("state %s outcome %+v, want seat 4 to win", g.State, g.Outcome)
	}
}

// ADR 0252 §3: one batch of departures can complete two pairs, and both
// players win together.
func TestStarTwoPlayersCanWinAtOnce(t *testing.T) {
	g := newStarGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	// Seats 3 and 4 lose in one state-based-action pass. Seat 0's
	// enemies (2, 3) and seat 1's (3, 4) are then all out.
	g.WithWriteLock(func() {
		g.Seats[3].Life = 0
		g.Seats[4].Life = 0
		g.runStateChecksLocked()
	})
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	want := GameOutcome{Kind: OutcomeWin, WinnerSeats: 0b00011, Cause: OutcomeCauseStarEnemiesOut}
	if *g.Outcome != want {
		t.Errorf("outcome %+v, want %+v", *g.Outcome, want)
	}
}

// ADR 0252 §3: a player who leaves in the batch that completes their
// own pair has left (CR 104.5) and doesn't win; if every player left
// loses at once the game is a draw (CR 104.4a).
func TestStarDepartedPlayerDoesNotWin(t *testing.T) {
	g := newStarGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	// Seats 0 and 3 lose together: seat 0's pair (2, 3) completes, but
	// seat 0 is out. Seat 1 (enemies 3, 4) and seat 4 (enemies 1, 2)
	// each have one enemy left.
	g.WithWriteLock(func() {
		g.Seats[0].Life = 0
		g.Seats[3].Life = 0
		g.runStateChecksLocked()
	})
	if g.State != StateActive {
		t.Fatalf("state %s outcome %+v, want the game to go on", g.State, g.Outcome)
	}
	g.WithWriteLock(func() {
		g.Seats[1].Life = 0
		g.Seats[4].Life = 0
		g.runStateChecksLocked()
	})
	if g.State != StateEnded || g.Outcome == nil || g.Outcome.Kind != OutcomeDraw {
		t.Fatalf("state %s outcome %+v, want a draw", g.State, g.Outcome)
	}
}

// ADR 0252 §3: a "can't win the game" gate stops a Star win (it is the
// variant's rule, not CR 104.2a), emits win_prevented, and the rule is
// read again at the next departure.
func TestStarWinRespectsCantWin(t *testing.T) {
	withCatalogGameEndGates(t)
	g := newStarGame(t)
	// Seat 1's Platinum Angel: its opponents, seat 0 among them, can't
	// win.
	angel := seedGatePermanent(g, g.Seats[1], testAngelOracle, "Test Platinum Angel")
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	if err := g.Concede(g.Seats[3].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateActive {
		t.Fatalf("seat 0 won through a can't-win gate: %+v", g.Outcome)
	}
	if n := countEvents(g, EventWinPrevented); n == 0 {
		t.Error("no win_prevented event")
	}
	// The Angel leaves; the next departure reads the rule again. Seat 1's
	// enemies are 3 and 4: seat 4 conceding completes it, and seat 0's
	// pair is complete too, so both win.
	destroyGate(t, g, angel)
	if err := g.Concede(g.Seats[4].ID); err != nil {
		t.Fatal(err)
	}
	if g.State != StateEnded || g.Outcome == nil {
		t.Fatalf("state %s, want ended", g.State)
	}
	if got := g.Outcome.WinnerSeatList(); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("winners %v, want seats 0 and 1", got)
	}
}

// The option survives a snapshot and a clone, and is additive (#522):
// only a Star table writes it. The view lists each player's enemies.
func TestStarSurvivesASnapshotAndAClone(t *testing.T) {
	g := newStarGame(t)
	if err := g.Concede(g.Seats[2].ID); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"star":true`) {
		t.Error(`the snapshot has no "star":true`)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	r, err := snap.Restore()
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	for _, h := range []*Game{r, g.Clone()} {
		if !h.StarInPlay() || h.SeatCap() != StarSeats {
			t.Fatal("the copy is not a Star game")
		}
		// The rule still reads: seat 3 leaving completes seat 0's pair.
		if err := h.Concede(h.Seats[3].ID); err != nil {
			t.Fatal(err)
		}
		if h.State != StateEnded || h.Outcome == nil || h.Outcome.Winner != h.Seats[0].ID {
			t.Errorf("copy: state %s outcome %+v, want seat 0 to win", h.State, h.Outcome)
		}
	}
	ffa, err := json.Marshal(newFourPlayerActiveGame(t).CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ffa), `"star"`) {
		t.Error(`a free-for-all snapshot carries "star"`)
	}
}
