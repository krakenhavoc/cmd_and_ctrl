package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// up_to_x_beyond_targets_test.go — #9974. Pest Infestation is "Destroy up
// to X target artifacts and/or enchantments. Create twice X 1/1 … Pests".
// Its Pests count X, not the targets, so the enumerator offers the largest
// X the seat can pay with no targets, beside the casts whose X is their
// target count. Before, every cast that made more Pests had to destroy
// more permanents, and with nothing targetable it was not offered at all.

const oraclePestInfestation = "1b704798-0c69-4c18-ac7e-42933ce90028"

func pestInfestationTable(t *testing.T, oppArtifacts int) (*game.Game, *game.Player, game.Card) {
	t.Helper()
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	clearHand(me)
	card := game.Card{
		Name: "Pest Infestation", TypeLine: "Sorcery",
		ManaCost: "{X}{X}{G}", OracleID: oraclePestInfestation,
	}
	card.InstanceID = handCard(me, card)
	// Five Forests: {X}{X}{G} pays X = 2.
	basics(g, me, "Forest", 5)
	for i := 0; i < oppArtifacts; i++ {
		battlefieldCard(g, opp, game.Card{Name: "Their Rock", TypeLine: "Artifact"})
	}
	advanceTo(t, g, game.StepPrecombatMain)
	return g, me, card
}

// pestCasts is each offered cast's (X, target count).
func pestCasts(t *testing.T, moves []legal.Move, card game.Card) map[[2]int]legal.Move {
	t.Helper()
	out := map[[2]int]legal.Move{}
	for _, m := range castMovesFor(moves, card.InstanceID) {
		x, n := castXAndTargets(t, m)
		if n > x {
			t.Errorf("%q targets %d at X=%d: up to X is a ceiling", m.Label, n, x)
		}
		out[[2]int{x, n}] = m
	}
	return out
}

func pestsOf(g *game.Game, p *game.Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Name == "Pest" {
			n++
		}
	}
	return n
}

func TestPestInfestationIsOfferedAtTheLargestXWithNoTargets9974(t *testing.T) {
	g, me, card := pestInfestationTable(t, 1)
	moves := legal.EnumerateFor(g, me.ID)
	casts := pestCasts(t, moves, card)
	if _, ok := casts[[2]int{1, 1}]; !ok {
		t.Errorf("X=1 destroying the one artifact is still offered: %v", labels(moves))
	}
	m, ok := casts[[2]int{2, 0}]
	if !ok {
		t.Fatalf("five Forests pay X=2: the cast with no targets is offered at X=2: %v", labels(moves))
	}
	for k := range casts {
		if k[1] == 0 && k[0] != 2 {
			t.Errorf("a no-target cast is offered at X=%d, not the largest X", k[0])
		}
	}
	dispatchAll(t, g, me.ID, moves)

	// It resolves: four Pests, and the opponent's artifact stays.
	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(m.Type), Player: m.Player, Caller: me.ID, Params: m.Params}); err != nil {
		t.Fatalf("cast %q: %v", m.Label, err)
	}
	for i := 0; i < 8 && g.Stack.Size() > 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass: %v", err)
		}
	}
	if n := pestsOf(g, me); n != 4 {
		t.Errorf("X=2 with no targets makes twice X Pests: got %d", n)
	}
}

func TestPestInfestationWithNothingTargetableIsStillOffered9974(t *testing.T) {
	g, me, card := pestInfestationTable(t, 0)
	moves := legal.EnumerateFor(g, me.ID)
	casts := pestCasts(t, moves, card)
	if len(casts) != 1 {
		t.Fatalf("with nothing to target the one cast is X=2 with no targets; got %v", labels(castMovesFor(moves, card.InstanceID)))
	}
	if _, ok := casts[[2]int{2, 0}]; !ok {
		t.Errorf("want X=2 with no targets: %v", labels(moves))
	}
	dispatchAll(t, g, me.ID, moves)
}

// Crackle with Power declares no XBeyondTargets: at X with no targets it
// does nothing, so no such cast is offered (#810), and an "up to X" card
// keeps announcing the X its targets need.
func TestUpToXWithoutXBeyondTargetsOffersNoEmptyCast9974(t *testing.T) {
	g := newTable(t)
	me := g.Seats[g.Turn.ActiveSeat]
	clearHand(me)
	crackle := handCard(me, game.Card{
		Name: "Crackle with Power", TypeLine: "Sorcery",
		ManaCost: "{X}{X}{X}{R}{R}", OracleID: oracleCrackleWithPower,
	})
	basics(g, me, "Mountain", 8)
	advanceTo(t, g, game.StepPrecombatMain)
	for _, m := range castMovesFor(legal.EnumerateFor(g, me.ID), crackle) {
		if x, n := castXAndTargets(t, m); n == 0 || x != n {
			t.Errorf("%q: X=%d with %d targets", m.Label, x, n)
		}
	}
}
