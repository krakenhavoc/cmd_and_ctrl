package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_far_removal.go is Config.DiscardKeepsLiveRemoval (#9965): a
// discard keeps a removal spell the bot can cast now, at a target the
// table shows, over a card in hand that is still far from castable.
//
// A hand card is kept at its body or its mana value, discounted by the
// mana it is short (card_choices.go's spellKeepValue), so a large body
// four mana short still keeps 0.6^4 of a large value: in bot301's seed
// 30100006 round 7 Pantlaza on five lands kept Zacama (2.13) and Apex
// Altisaur (2.03), both nine-drops four mana short, and discarded Path
// to Exile (1.50 with its answer premium), its only interaction.
//
// bot306 tried a floor on the answer's own keep (a share of its best
// target, or a fixed number) and dropped it: it moved twelve settled
// discard and look tests. This compares the answer only with the cards
// it would be kept over. A lasting removal spell that is castable now
// (manaShort 0) and has a live target (an opposing permanent among its
// stamped legal targets that it removes, or with none stamped, one its
// target mode could name) keeps at least farRemovalEdge above the best
// keep price among the nonland cards in hand that are farRemovalShort or
// more mana short. With no such card the price is unchanged, so every
// comparison between near-castable cards stays as it was. It reads only
// discardKeepPrice, the cleanup discard's price (both of #9965's windows
// were the cleanup), not a discard prompt, a library look or the opening
// bottom.

const (
	// farRemovalShort is how many mana short a card has to be to count
	// as far from castable.
	farRemovalShort = 3
	// farRemovalEdge is how far above the best far card such an answer
	// is kept.
	farRemovalEdge = 0.25
)

// farRemovalKeep is the keep price v of hand card c, raised for live
// removal over the hand's far cards.
func (st *state) farRemovalKeep(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.DiscardKeepsLiveRemoval || c == nil || st.seat == nil || !isRemovalSpell(c) || !lastingRemoval(c) {
		return v
	}
	sources := st.manaSources()
	if st.manaShort(cfg, c, sources, "") > 0 || st.deadInHand(cfg, c) || !st.removalHasLiveTarget(c) {
		return v
	}
	top := v
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || isLand(h) || st.manaShort(cfg, h, sources, "") < farRemovalShort {
			continue
		}
		top = max(top, st.keepFromDiscard(cfg, h)-st.discardPayoff(cfg, h)+farRemovalEdge)
	}
	return top
}

// removalHasLiveTarget reports whether removal spell c in hand has an
// opposing permanent to remove now: one of its stamped legal targets it
// removes, or, with none stamped, one its target mode could name
// (tutor_board.go's idleRemoval).
func (st *state) removalHasLiveTarget(c *protocol.CardView) bool {
	ids := handLegalCards(c)
	if len(ids) == 0 {
		switch c.TargetMode {
		case "", "player", "stack_spell", "stack_ability", "stack_item", "card_in_graveyard":
			return false
		}
		return !st.idleRemoval(c)
	}
	for _, id := range ids {
		if b := st.bf[id]; b != nil && b.Controller != st.me && spellRemoves(c, b) {
			return true
		}
	}
	return false
}
