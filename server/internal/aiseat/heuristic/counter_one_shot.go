package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_one_shot.go is Config.CounterOneShotByEffect (#8495): a
// one-shot permanent spell is priced as a counter target by what its
// effect denies, not by its body.
//
// counterThreatOf prices a permanent spell by its board body
// (permanentValue), and a utility permanent's flat body is worth more
// than a cheap effect. Seed 1770000 (game 0), turn 5: seat 1 cast a free
// Fierce Guardianship at the leader's Wayfarer's Bauble, priced 1.60 ×
// 1.5 = 2.40 against a keep bar of 1.67. The Bauble's only row is "{2},
// {T}, Sacrifice this artifact: search for a basic land", so countering
// it denies about one land: a Rampant Growth prices at 0.60, and a
// Divination at 0.90.
//
// With the switch on, a noncreature permanent spell whose every ability
// row is activated and sacrifices its own source (the row's
// `sacrifice_self`, read off the cost by the engine) is priced like a
// nonpermanent spell of its mana value. A permanent with any other row,
// a mana row, a static or a trigger (Mind Stone, an Aura) keeps its body.

// oneShotPermanent reports whether c is a noncreature permanent whose
// every ability row is an activated row that sacrifices it.
func oneShotPermanent(c *protocol.CardView) bool {
	if isCreature(c) || !isPermanentSpell(c) || len(c.AbilityRows) == 0 {
		return false
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind != "activated" || !r.SacrificeSelf {
			return false
		}
	}
	return true
}
