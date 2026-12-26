package legal_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// team_fullest_sets_test.go — data119 (#8521, seed 1190200). At a
// Two-Headed Giant table (ADR 0248) Lord Windgrace's −11 was offered, as
// "the fullest set of opposing permanents", a set that held the teammate's
// two planeswalkers, and no set of the other team's permanents alone. A
// teammate is not an opponent (CR 102.3): its permanents are on the
// seat's own side of fullestSets.
func TestFullestSetsKeepTheTeammateOnTheSeatsSide(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Commander %d", i), uuid.Nil)}
		for j := range 20 {
			deck = append(deck, game.NewCard(fmt.Sprintf("Filler %d-%d", i, j), uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("Seat%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 90))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	active := g.Seats[g.Turn.ActiveSeat]
	mate := g.Seats[g.Turn.ActiveSeat^1]
	clearHand(active)
	wg := battlefieldCard(g, active, game.Card{
		Name: "Lord Windgrace", TypeLine: "Legendary Planeswalker — Windgrace",
		OracleID: oracleLordWindgrace, Counters: map[string]int{"loyalty": 11},
	})
	power := map[uuid.UUID]float64{wg: 1}
	mates := map[string]bool{}
	for i := range 3 {
		// The teammate's creatures rank highest: a ranking that does not
		// know teams would put them first.
		id := battlefieldCard(g, mate, creature(fmt.Sprintf("Mate %d", i), "{G}", 20+i, 20+i))
		mates[id.String()] = true
		power[id] = float64(20 + i)
	}
	theirs := map[string]bool{}
	for k, s := range g.Seats {
		if k == g.Turn.ActiveSeat || k == g.Turn.ActiveSeat^1 {
			continue
		}
		for i := range 3 {
			id := battlefieldCard(g, s, creature(fmt.Sprintf("Theirs %d-%d", k, i), "{G}", i+1, i+1))
			theirs[id.String()] = true
			power[id] = float64(i + 1)
		}
	}
	advanceTo(t, g, game.StepPrecombatMain)
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		OrderTargets:      func(c legal.TargetCandidate) float64 { return power[c.ID] },
		FullestTargetSets: true,
	})
	sets := minusElevens(t, moves, wg)
	opposingSix := false
	for _, s := range sets {
		var m, o int
		for _, id := range s {
			switch {
			case mates[id]:
				m++
			case theirs[id]:
				o++
			}
		}
		if m > 0 && o > 0 {
			t.Errorf("a −11 set mixes %d of the teammate's permanents with %d of the other team's", m, o)
		}
		opposingSix = opposingSix || o == 6
	}
	if !opposingSix {
		t.Errorf("no −11 names the other team's six permanents; sizes %v", sizes(sets))
	}
}
