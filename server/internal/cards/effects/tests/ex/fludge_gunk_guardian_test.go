package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fludge_gunk_guardian_test.go — S82 seam S9-01 (#6479): Fludge's own entry
// and another Ooze entering under its controller's control each shuffle
// three Gunk into every opponent's library; an opponent's Ooze and a
// creature of another type do nothing.

const fludgeOracle = "f281fb62-83d8-4721-b1d1-20aab3e008cf"

func fludgeGunkIn(p *game.Player) int {
	n := 0
	for _, c := range p.Library.Cards {
		if c.Name == effects.GunkName && c.TokenCard && c.Owner == p.ID {
			n++
		}
	}
	return n
}

func TestFludgeShufflesGunkForItselfAndAnotherOoze(t *testing.T) {
	spec, ok := effects.Lookup(fludgeOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.CastCatalogSpell(t, g, "Fludge, Gunk Guardian", "Legendary Creature — Slug Ooze", fludgeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := 3
		if p.ID == me.ID {
			want = 0
		}
		if got := fludgeGunkIn(p); got != want {
			t.Errorf("after Fludge entered %s has %d Gunk, want %d", p.Name, got, want)
		}
	}

	// Another Ooze of mine: three more each. A Bear of mine and an
	// opponent's Ooze: nothing.
	effectstest.EnterFromHand(t, g, me.ID, "Ooze Pal", "Creature — Ooze", "")
	effectstest.EnterFromHand(t, g, me.ID, "Bear Pal", "Creature — Bear", "")
	effectstest.EnterFromHand(t, g, opp.ID, "Their Ooze", "Creature — Ooze", "")
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := fludgeGunkIn(opp); got != 6 {
		t.Errorf("after another Ooze the opponent has %d Gunk, want 6", got)
	}
	if got := fludgeGunkIn(me); got != 0 {
		t.Errorf("you have %d Gunk", got)
	}
}
