package botarena

import (
	"context"
	"testing"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// star_internal_test.go: arena runs at a Star table (ADR 0252, star.go).

func starSeatSpecs() []SeatSpec {
	out := make([]SeatSpec, StarSeats)
	for i := range out {
		out[i] = SeatSpec{Tier: tiers.Heuristic}
	}
	return out
}

// Position p's enemies are p+2 and p+3; StarFireOf splits the pressure
// record by them.
func TestStarFireSplitsEnemiesFromAllies(t *testing.T) {
	m := func() [][]int {
		out := make([][]int, StarSeats)
		for i := range out {
			out[i] = make([]int, StarSeats)
		}
		return out
	}
	att, rem := m(), m()
	att[0][2], att[0][3], att[0][1], att[4][0] = 2, 1, 4, 1 // 0→2,3 enemies; 0→1 ally; 4→0 ally
	rem[1][3] = 1                                           // 1→3 enemy
	r := GameResult{Seats: make([]SeatResult, StarSeats), Pressure: &PressureReport{Turns: []PressureTurn{{Attacks: att, Removed: rem}}}}
	got := StarFireOf(r)
	want := StarFire{EnemyAttacks: 3, AllyAttacks: 5, EnemyRemoved: 1}
	if got != want {
		t.Errorf("StarFireOf = %+v, want %+v", got, want)
	}
}

// The Star tally counts games by cause, and the Play tables count a
// shared Star win as each winner's.
func TestStarTallyAndSharedWins(t *testing.T) {
	seats := func() []SeatResult {
		out := make([]SeatResult, StarSeats)
		for p := range out {
			out[p] = SeatResult{Position: p, Spec: SeatSpec{Tier: tiers.Heuristic}}
		}
		return out
	}
	games := []GameResult{
		{Seats: seats(), Winner: 0, Cause: game.OutcomeCauseStarEnemiesOut},
		{Seats: seats(), Winner: -1, Winners: []int{0, 1}, Cause: game.OutcomeCauseStarEnemiesOut},
		{Seats: seats(), Winner: -1},
	}
	var st *StarSummary
	acc := newRunAcc(StarSeats)
	acc.star()
	for _, g := range games {
		st = st.add(g)
		acc.add(g)
	}
	if st.Games != 3 || st.ByCause[game.OutcomeCauseStarEnemiesOut] != 2 || st.ByCause["none"] != 1 {
		t.Errorf("Star tally %+v", st)
	}
	var sum Summary
	acc.fill(&sum, StarSeats)
	h := string(tiers.Heuristic)
	if got := sum.PerPolicy[h]; got.Games != 15 || got.Wins != 3 || got.Losses != 7 || got.Draws != 5 {
		t.Errorf("Star totals = games %d wins %d losses %d draws %d", got.Games, got.Wins, got.Losses, got.Draws)
	}
}

func TestStarConfigValidates(t *testing.T) {
	ok := Config{Seats: starSeatSpecs(), Games: 1, Star: true}
	if err := ok.Validate(); err != nil {
		t.Errorf("five-seat Star: %v", err)
	}
	four := Config{Seats: starSeatSpecs()[:4], Games: 1, Star: true}
	if err := four.Validate(); err == nil {
		t.Error("a four-seat Star run validated")
	}
	five := Config{Seats: starSeatSpecs(), Games: 1}
	if err := five.Validate(); err == nil {
		t.Error("five seats without Star validated")
	}
}

// A real Star game: five heuristic seats on the battle deck play to a
// result or the turn budget, and the result names the seats. The wall is
// for the race detector, which takes the game from 13 seconds to about 120,
// and for sharing the cores with the package's other lockstep games.
func TestPlayAStarGame(t *testing.T) {
	ParallelGame(t) // #10342: a lockstep game, beside the others like it
	cfg := Config{
		Seats: starSeatSpecs(), Games: 1, Seed: 852400, TurnBudget: 12, Wall: 15 * time.Minute,
		Lockstep: true, Star: true, Runner: aiseat.Config{BlockGrace: -1},
	}.withDefaults()
	res, err := Play(context.Background(), cfg, cfg.Seed, Order(StarSeats, 0, false))
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	if len(res.Seats) != StarSeats || res.Stalled {
		t.Fatalf("seats %d stalled %v", len(res.Seats), res.Stalled)
	}
	if res.Pressure == nil {
		t.Error("a Star run records no pressure")
	}
	if res.State == game.StateEnded && res.Cause == "" {
		t.Error("an ended game has no cause")
	}
}
