package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_damage.go is Config.PriceEnterDamage (#8051): a permanent whose
// enters trigger deals damage to a creature an opponent controls is
// priced with the kill that damage makes.
//
// Skysovereign, Consul Flagship's "Whenever Skysovereign enters or
// attacks, it deals 3 damage to target creature or planeswalker an
// opponent controls" is a triggered row, and the cast was priced by the
// body alone: a flat +1.90 in all 22 windows of data79's games, so
// Mastery of the Unseen was cast over a Skysovereign that kills an 8/3
// Zinnia, Valley's Voice (seed 7979303, round 7). #7040 priced an enters
// destroy or exile (enter_removal.go); damage had no field. The card now
// declares `enters_damages_creature` (the damage), and the trigger is
// priced as a removal spell's pick (targetsValue) on the best opposing
// creature the damage kills (damageKills, with the card as the source).
// No kill on the board, no price: the damage alone is not priced.
//
// Off (the baseline and `heuristic-without:PriceEnterDamage`) the trigger
// is left out, as before.

// enterDamageValue is what c's declared enters damage is worth: the
// removal price of the best creature an opponent controls that it kills.
func (p *Policy) enterDamageValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceEnterDamage || c == nil || c.Purpose == nil || c.Purpose.EntersDamagesCreature <= 0 || st.view == nil {
		return 0
	}
	dmg := c.Purpose.EntersDamagesCreature
	var best float64
	for i := range st.view.Battlefield.Cards {
		t := &st.view.Battlefield.Cards[i]
		if t.Controller == st.me || !isCreature(t) || st.passesAway(t) || st.ownPasser(t) {
			continue
		}
		if hasKeyword(t, "hexproof") || hasKeyword(t, "shroud") || !damageKills(c, t, limitedDamage(t, dmg)) {
			continue
		}
		if v := st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: t.InstanceID}}); v > best {
			best = v
		}
	}
	return best
}
