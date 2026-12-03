package game

// block_tapped_blockers.go — "Tapped creatures you control can block as
// though they were untapped" (Masako the Humorless; BlockRule.TappedCanBlock).
//
// CR 509.1a: "The defending player chooses which creatures they control, if
// any, will block. The chosen creatures must be untapped." BlockerEligible is
// that per-card test without a Game; blockerEligibleLocked is the same test
// with the permission read, and it is the one every engine reader of "may
// this creature block" calls: the block generator (and so the legal-move
// enumerator and the bot), the #328 block-decision signal, the CR 509.1c
// requirement search and Camouflage's piles.

import "github.com/google/uuid"

// blockerEligibleLocked is BlockerEligible, except that a tapped creature is
// eligible while its controller controls a permanent with a TappedCanBlock
// rule.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) blockerEligibleLocked(b *Card, seat uuid.UUID) bool {
	if BlockerEligible(b, seat) {
		return true
	}
	if b == nil || !b.Tapped || b.Controller != seat || !b.IsCreature() {
		return false
	}
	if b.BlockingTarget != uuid.Nil && !blockerHasRoom(b) {
		return false
	}
	return g.tappedCanBlockLocked(b)
}

// tappedCanBlockLocked reports whether a TappedCanBlock rule binds the
// tapped creature b: one read off a permanent b's controller controls.
//
// Caller must hold g.mu (read or write) with fresh layers. Reads only.
func (g *Game) tappedCanBlockLocked(b *Card) bool {
	found := false
	g.forEachBlockRuleLocked(func(r BlockRule, source *Card) bool {
		if source == nil || findBattlefieldCard(g, source.InstanceID) == nil {
			return true
		}
		if (r.TappedCanBlock && source.Controller == b.Controller) || r.AllTappedCanBlock {
			found = true
			return false
		}
		return true
	})
	return found
}
