package testsds

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const equalTreatmentOracle = "beef71f4-f607-4718-9fde-98e8d7871ce9"

// Equal Treatment: for the rest of the turn every source's damage of 1
// or more becomes 2 — a big hit shrinks, a ping grows, to players and
// creatures alike — and the caster draws a card. The next turn it is
// gone.
func TestEqualTreatmentSetsEveryHitToTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if me.ID == opp.ID {
		opp = g.Seats[0]
	}
	effectstest.StockLibraryFor(g, me, 5)
	mine := effectstest.P2Tough(g, me.ID, "Mine")
	theirs := effectstest.P2Tough(g, opp.ID, "Theirs")
	effectstest.CastCatalogSpell(t, g, "Equal Treatment", "Instant", equalTreatmentOracle, nil)
	hand := effectstest.HandSize(me)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSize(me); got != hand+1 {
		t.Errorf("hand %d after resolving, want %d: draw a card", got, hand+1)
	}

	oppLife, myLife := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	effectstest.P2Ping(t, g, mine, opp.ID, 7)
	effectstest.P2Ping(t, g, theirs, me.ID, 1)
	effectstest.P2Ping(t, g, mine, theirs, 3)
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-2 {
		t.Errorf("opponent life %d, want %d: 7 becomes 2", got, oppLife-2)
	}
	if got := effectstest.LifeOf(g, me.ID); got != myLife-2 {
		t.Errorf("your life %d, want %d: 1 becomes 2", got, myLife-2)
	}
	if got := effectstest.DamageMarkedOn(g, theirs); got != 2 {
		t.Errorf("their creature has %d damage, want 2: 3 becomes 2", got)
	}

	// It lasts this turn only: it ends in the cleanup step (CR 514.2).
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	effectstest.AdvanceToUpkeepOf(t, g, next)
	oppLife = effectstest.LifeOf(g, opp.ID)
	effectstest.P2Ping(t, g, mine, opp.ID, 5)
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-5 {
		t.Errorf("opponent life %d next turn, want %d: the effect ended", got, oppLife-5)
	}
}
