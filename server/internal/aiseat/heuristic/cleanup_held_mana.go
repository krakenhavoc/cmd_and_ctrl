package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// cleanup_held_mana.go is Config.LastMainKeepsDoomedHeld (#8622): in the
// bot's postcombat main phase, a weaker cast does not spend the mana of a
// held instant that the cleanup would discard.
//
// #6969's ReleaseBeforeCleanup (cleanup_release.go) casts such an instant
// in the bot's own end step, and the second main phase holds it so the
// release can wait for that step. takeSpendsHeld (#7084) keeps a held
// card's mana only at instant speed, and prices the hold at
// holdRemovalShare of its cast. So in the second main phase nothing kept
// the mana, and by the end step it was gone. In data120's seed 12000103,
// round 6, the bot held Infernal Grasp (+4.18) with 11 cards in hand, cast
// Baleful Strix (+3.73) with the mana, and discarded the Grasp at cleanup.
//
// A card the cleanup throws away has no later turn to wait for, so the
// hold is worth the whole cast: the take waits when it is worth less, and
// paying for it would leave the held card uncastable. The take's own card
// leaves the hand, so the held card must still be discarded without it.

// takeStrandsDoomedHeld reports whether take, priced takeVal, would leave
// a held cast that this turn's cleanup discards uncastable while the held
// cast is worth more (Config.LastMainKeepsDoomedHeld).
func (p *Policy) takeStrandsDoomedHeld(st *state, moves []legal.Move, take int, takeVal float64, held []int, heldVals []float64) bool {
	if !p.cfg.LastMainKeepsDoomedHeld || !p.cfg.ReleaseBeforeCleanup || take < 0 || !st.myTurn || st.step != "postcombat_main" || st.seat == nil {
		return false
	}
	cost, ok := p.moveCost(st, moves[take])
	if !ok || cost.total() == 0 {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	for k, h := range held {
		hc, ok := p.heldCastOf(st, moves, h, heldVals[k])
		if !ok || hc.id == castID(moves[take]) || hc.value <= takeVal {
			continue
		}
		if !p.cleanupDiscardsWithout(st, moves[h], castID(moves[take])) {
			continue
		}
		if costLeavesHeld(base, cost, hc.cost) {
			return true
		}
	}
	return false
}
