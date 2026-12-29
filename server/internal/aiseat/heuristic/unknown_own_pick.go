package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// unknown_own_pick.go is #9989's Config.UnknownOwnPickZero.
//
// cardTargetValue prices every pick of the bot's own permanent, and since
// #8521 its teammate's, at the flat OwnPermanentTarget (+0.40), on the
// reading that a spell aimed at its own side is a pump or a protection.
// PriceOwnRemoval (own_removal.go) and harmful_target.go correct that only
// when the card declares `remove` or the clause is Harmful. A spell that
// declares nothing kept the bonus, so each pick of its own team's
// permanents added +0.40: Pest Infestation, with no purpose declared,
// priced "X=2, destroy the emperor's Fellwar Stone and Lightning Greaves"
// at +2.60 over "X=1" at +1.00 (#9974's window, Emperor seed 12810301,
// turn 5). bot311's scan of the catalog found 103 instants and sorceries
// that print "destroy target" or "exile target" with no opponent in the
// clause and declare no purpose, no Harmful and no Beneficial.
//
// Nothing says what such a pick does, so it is worth nothing either way:
// with the switch on, a pick of the bot's own or its teammate's permanent
// by an instant or sorcery whose statement and card declare no purpose,
// whose pick has no target entry and whose clause is neither Harmful nor
// Beneficial is priced at 0, not OwnPermanentTarget. When every pick of
// the cast is such a pick, the mana-value proxy for what an undeclared
// spell does is dropped as well, as onlyRemovesOwn drops it: most such
// spells in the catalog are removal, and nothing the spell does then
// reaches an opponent. A declared pump, protection or removal keeps its
// own price, and so does a permanent spell's pick (an Aura's host).

// unknownOwnPicks is what the cast's picks of the bot's own team's
// permanents were priced for an effect nobody declared, for the caller to
// subtract (Config.UnknownOwnPickZero).
// all reports whether every pick of the cast is one, and there is one.
func (p *Policy) unknownOwnPicks(st *state, card *protocol.CardView, cp castParams, targets []targetRef) (v float64, all bool) {
	if !p.cfg.UnknownOwnPickZero || card == nil || isPermanentSpell(card) || !qualifiesOnly(card.Purpose) {
		return 0, false
	}
	n := 0
	for _, t := range targets {
		if t.Kind != "card" {
			continue
		}
		bc := st.bf[t.ID]
		if bc == nil || st.bounced[t.ID] || !(st.countsAsMine(bc) || st.mateCard(bc)) || st.symmetricDamageThreat(p.cfg, bc) > 0 {
			continue
		}
		if castHarmful(card, cp, t) || castBeneficial(card, cp, t) || p.castRemovesOwn(st, card, cp, t) ||
			castEntryFor(card, cp, t) != nil || !qualifiesOnly(castStatementPurpose(card, cp, t)) {
			continue
		}
		n++
	}
	return float64(n) * p.cfg.OwnPermanentTarget, n > 0 && n == len(targets)
}
