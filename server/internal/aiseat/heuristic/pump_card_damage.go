package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_card_damage.go is Config.PricePumpDamageByLife (#8715): a pump card
// cast on the bot's own attacker that nothing blocks, or can block, is
// priced by the damage it adds at the life of the seat it hits.
//
// temporaryBenefitValue pays Brute Force there 0.90 for three damage
// (DamageToOpponent a point) and CombatGrant (0.50) for a creature in
// combat, and the cast charges the card, 1.20: +0.20 at every life total,
// which clears spareCombatGrant's bar. CombatGrant stands for a combat the
// pump may win, and this one is already settled: the damage is all the pump
// does. In bot221's 96 games 63 of the 76 cards cast under that bar were
// cast at exactly +0.20, one of them at a seat on 38.
//
// With the switch on, such a pick is worth the attack it adds, as before,
// and in place of CombatGrant what the damage takes from the seat below
// Weights.DangerLife on the life curve (lifeLossCost), counted from the
// life the swing's other unblocked damage leaves it. Three damage at a
// seat on 38 no longer pays for the card; at a seat on 10 it does.
//
// A kill (LethalBonus), a save (grantSave), a grant with a choice of
// keywords, a blocked attacker and an activation keep their price.

// pumpCardDamage is what the pick t of the cast self is worth under
// Config.PricePumpDamageByLife, or false when it is priced as before.
func (p *Policy) pumpCardDamage(st *state, t targetRef, e *protocol.TargetPurposeView, self *protocol.CardView) (float64, bool) {
	if !p.cfg.PricePumpDamageByLife || !st.myTurn || self == nil || !isType(self, "instant") ||
		e == nil || e.UntilEndOfTurn != targetBenefit || e.Pump == nil || e.Pump.Power <= 0 ||
		len(e.Pump.OneOf) > 0 || t.Kind == "player" {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || c.Controller != st.me || c.AttackingTarget == "" {
		return 0, false
	}
	def := st.seatByID(c.AttackingTarget)
	if def == nil {
		return 0, false
	}
	switch st.step {
	case "declare_attackers":
		if st.attackersBlockable() {
			return 0, false
		}
	case "declare_blockers":
		if blockedNow(st, c) {
			return 0, false
		}
	default:
		return 0, false
	}
	gain, lethal := p.pumpAttackGain(st, c, e.Pump)
	if lethal {
		return 0, false
	}
	if _, ok := p.grantSave(st, c, e.Pump); ok {
		return 0, false
	}
	if ev := st.evals[def.ID]; ev != nil && ev.CantLoseLife {
		return gain, true
	}
	dbl := p.attackDamageFactor(st, def.ID)
	through := 0
	for _, a := range st.bf {
		if a.Controller == st.me && a.AttackingTarget == def.ID && !blockedNow(st, a) {
			through += combatPower(a) * dbl
		}
	}
	added := (combatPower(pumped(c, []*protocol.PurposeView{{Pump: e.Pump}})) - combatPower(c)) * dbl
	loss := float64(added)
	return gain + st.w.lifeLossCost(def.Life-through, loss) - st.w.Life*loss, true
}
