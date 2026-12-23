package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// hand_mana_self_cast_test.go — tapaudit17. A Spirit Guide is on the
// stack by the time its own cost is paid (CR 601.2a before CR 601.2g),
// so two Mountains do not cast Simian Spirit Guide {2}{R}: the move
// list must not offer the cast its own exile ability would fund. The
// audit's tables offered it eight times and the engine refused each.
func TestSpiritGuideCastIsNotFundedByItself(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	battlefieldCard(g, active, basic("Mountain", "Mountain"))
	battlefieldCard(g, active, basic("Mountain", "Mountain"))
	guide := handCard(active, spiritGuideCard("Simian Spirit Guide", "{R}"))
	advanceTo(t, g, game.StepPrecombatMain)

	if got := castMovesOf(legal.EnumerateFor(g, active.ID), guide); len(got) != 0 {
		t.Fatalf("offered %v with two Mountains: the Guide's own exile pays nothing for its cast", labels(got))
	}

	// With a third Mountain the cast is offered, and the engine takes it.
	battlefieldCard(g, active, basic("Mountain", "Mountain"))
	moves := legal.EnumerateFor(g, active.ID)
	if got := castMovesOf(moves, guide); len(got) == 0 {
		t.Fatal("no cast offered with three Mountains")
	}
	dispatchAll(t, g, active.ID, castMovesOf(moves, guide))
}
