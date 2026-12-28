package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_answer.go is Config.LookWantsAnswer (#7147): a removal spell taken
// from a look into the bot's hand is worth what it would remove, when the
// bot holds nothing else that removes it.
//
// libraryPickValue prices an instant or sorcery by its mana value and a
// creature by its body, so a cheap answer lost to any body. In
// judged-879cd731-1569-s1 Dragonlord Ojutai took Welcoming Vampire over
// Stroke of Midnight, with Lazav and Olivia across the table and only
// counterspells to answer them.
//
// The price is the one a cast of the spell pays for its target:
// cardTargetValue times RemovalConfidence, less what the removal gives
// back. An instant adds a card's worth (Weights.Hand, the floor
// libraryPickValue gives one): it waits for the best target the table
// shows until it is cast, and a body is what it is. The targets are the
// option's own legal_targets, which the server stamps on a look's options,
// so a filter ("artifact or enchantment"), hexproof and protection are
// already read. An option without them gets no price here, and neither does:
//
//   - a spell the bot could not cast next turn (manaShort);
//   - removal that does not last (a flicker, a phase-out, a threaten, a
//     change that ends with the turn);
//   - damage short of a creature's toughness;
//   - a permanent a removal spell in the bot's hand already answers: the
//     second one is worth what it was before.

// lookAnswerValue is Config.LookWantsAnswer's price of taking removal c
// into hand. Zero when it answers nothing the hand does not.
func (st *state) lookAnswerValue(cfg Config, c *protocol.CardView) float64 {
	if !cfg.LookWantsAnswer || c == nil || !isRemovalSpell(c) || !lastingRemoval(c) || st.manaShort(cfg, c, st.manaSources(), "") > 0 {
		return 0
	}
	held := st.heldAnswerTargets(cfg, c)
	best := 0.0
	// #9477 (bounce_price.go): an answer that only returns its target.
	defer st.markBounces(cfg, cardRefs(handLegalCards(c), 0), func(targetRef) *protocol.PurposeView { return c.Purpose })()
	for _, id := range handLegalCards(c) {
		b := st.bf[id]
		if b == nil || b.Controller == st.me || held[id] || !spellRemoves(c, b) {
			continue
		}
		best = max(best, st.cardTargetValue(cfg, id))
	}
	v := cfg.RemovalConfidence*best - st.removalReturnPrice(cfg, c)
	if v <= 0 {
		return 0
	}
	if isType(c, "instant") {
		v += st.w.Hand
	}
	return v
}

// heldAnswerTargets is the permanents a removal spell in the bot's hand
// other than c, one its sources pay for, already removes.
func (st *state) heldAnswerTargets(cfg Config, c *protocol.CardView) map[string]bool {
	out := map[string]bool{}
	hand := st.seatHand()
	for i := range hand {
		h := &hand[i]
		if h.InstanceID == c.InstanceID || !isRemovalSpell(h) || !lastingRemoval(h) || st.manaShort(cfg, h, st.manaSources(), "") > 0 {
			continue
		}
		for _, id := range handLegalCards(h) {
			if b := st.bf[id]; b != nil && spellRemoves(h, b) {
				out[id] = true
			}
		}
	}
	return out
}

// lastingRemoval reports whether what c does to its target outlives the
// turn.
func lastingRemoval(c *protocol.CardView) bool {
	if c.Purpose == nil || c.Purpose.Targets == nil {
		return true
	}
	return !slices.ContainsFunc(*c.Purpose.Targets, func(t protocol.TargetPurposeView) bool {
		return t.Flickers || t.PhasesOut || t.Threatens || t.UntilEndOfTurn != ""
	})
}

// spellRemoves reports whether removal spell c is enough for permanent b:
// a declared damage amount must reach its toughness, and an indestructible
// permanent has to be exiled or returned.
func spellRemoves(c, b *protocol.CardView) bool {
	if c.Purpose.Targets != nil {
		for _, t := range *c.Purpose.Targets {
			if t.Damage > 0 {
				return isCreature(b) && !hasKeyword(b, "indestructible") && t.Damage >= b.Toughness-b.DamageMarked
			}
		}
	}
	return c.Purpose.RemovesByExile || c.Purpose.RemovesByBounce || !hasKeyword(b, "indestructible")
}
