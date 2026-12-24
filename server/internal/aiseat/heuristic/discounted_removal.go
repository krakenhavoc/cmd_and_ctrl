package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// discounted_removal.go is #7627's Config.DiscountReleasesRemoval: instant
// removal that costs less because its pick is attacking is not held for a
// later turn.
//
// HoldInstantRemoval (#6596) keeps removal while its pick attacks another
// player, since the same cast is on offer later. Not at the same price for
// Ephara's Dispersal ("costs {2} less to cast if it targets an attacking
// creature"): in judged-e2e0dba4-706-s3 it was {U} at Bello, a 9/9 with
// six +1/+1 counters attacking another seat, and {2}{U} at anything at
// home, and the bot held it.
//
// The view has no word for why a cast is cheaper, so the discount is read
// from the move: at least discountedBy less than the card's printed mana,
// more than one cost reducer takes off every spell.

// discountedBy is the least mana off the printed cost that counts.
const discountedBy = 2

// discountEndsWithCombat reports whether cast m of card at c, an opposing
// creature, is offered at a discount c's attack gives.
func (p *Policy) discountEndsWithCombat(m legal.Move, card, c *protocol.CardView) bool {
	if !p.cfg.DiscountReleasesRemoval || c.AttackingTarget == "" || m.Cost == nil || m.Cost.Mana == "" {
		return false
	}
	return manaValue(card.ManaCost, 0)-manaValue(m.Cost.Mana, 0) >= discountedBy
}
