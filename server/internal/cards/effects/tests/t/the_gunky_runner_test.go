package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_gunky_runner_test.go — S82 seam S8-36 (#6479): The Gunky Runner's
// entry shuffles three Gunk into each opponent's library, and an
// opponent's life loss shuffles that many into theirs.

const gunkyRunnerOracle = "7d3b14c9-0a0a-479b-a7fe-a87ec708e74d"

func gunkIn(p *game.Player) int {
	n := 0
	for _, c := range p.Library.Cards {
		if c.Name == effects.GunkName && c.TokenCard && c.Owner == p.ID {
			n++
		}
	}
	return n
}

func TestTheGunkyRunnerShufflesGunkIntoOpponentsLibraries(t *testing.T) {
	spec, ok := effects.Lookup(gunkyRunnerOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	runner := effectstest.CastCatalogSpell(t, g, "The Gunky Runner", "Legendary Creature — Slug Gamer", gunkyRunnerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := 3
		if p.ID == me.ID {
			want = 0
		}
		if got := gunkIn(p); got != want {
			t.Errorf("%s has %d Gunk, want %d", p.Name, got, want)
		}
	}

	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(runner, opp.ID, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(runner, me.ID, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := gunkIn(opp); got != 5 {
		t.Errorf("after losing 2 life the opponent has %d Gunk, want 5", got)
	}
	if got := gunkIn(me); got != 0 {
		t.Errorf("your own life loss gave you %d Gunk", got)
	}
}
