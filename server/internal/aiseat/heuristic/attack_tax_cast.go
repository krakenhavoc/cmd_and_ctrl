package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_tax_cast.go is #8170's Config.PriceAttackTaxCasts (data89): a
// permanent that taxes each creature attacking its controller
// (Purpose.AttackTaxOnYou: Ghostly Prison, Propaganda, Windborn Muse 2;
// Baird, Steward of Argive, Archon of Absolution 1) is priced by the
// attacks it stops.
//
// Ghostly Prison was a flat +0.80 at any life and against any board. In
// seed 8989207, round 11, seat 3 was on 3 life in front of a seat with
// about 20 creatures and cast Metamorphosis Fanatic (+5.46) and Ancient
// Cellarspawn (+3.70) over it with 10 mana. One Loyal Warhound then killed
// it.
//
// The price reads the attack attackReach reads (declared_life.go): the
// worst one opponent's creatures can do, with half of their non-evasive
// power blocked when the bot has a creature. Under the tax each opponent
// attacks with only as many creatures as its mana permanents pay for, the
// biggest first. A land or rock it tapped on its own turn counts, since it
// untaps before that opponent's next attack. The cast is worth the life the
// tax keeps from the worst attack, before and after it, on LifeCostValue's
// curve over engine_yield.go's window. When the worst untaxed attack is
// lethal and no taxed one is, it is worth a lethal save (shield_save.go's
// shieldLethalSave) instead. Attacks by two opponents are not added up. Off,
// the declaration is not read, as before.

// attackTaxCastValue is what c's attack tax on the bot is worth.
func (p *Policy) attackTaxCastValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceAttackTaxCasts || c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.AttackTaxOnYou <= 0 {
		return 0
	}
	if st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	tax, life := c.Purpose.AttackTaxOnYou, st.myEval.Life
	blocked := st.myEval.CreatureCount > 0
	worst, worstTaxed := 0, 0
	for _, o := range st.opps {
		var powers []attackerPower
		mana := 0
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.Controller != o.ID {
				continue
			}
			// Every mana permanent untaps before that opponent attacks,
			// so one it tapped on its own turn counts too.
			if len(b.ManaAbilities) > 0 || isLand(b) {
				mana++
			}
			if isCreature(b) {
				if pw := combatPower(b); pw > 0 {
					powers = append(powers, attackerPower{power: pw, evasive: evasive(b)})
				}
			}
		}
		slices.SortFunc(powers, func(a, b attackerPower) int { return b.reach(blocked) - a.reach(blocked) })
		full, taxed := 0, 0
		for i, a := range powers {
			full += a.reach(blocked)
			if i < mana/tax {
				taxed += a.reach(blocked)
			}
		}
		worst, worstTaxed = max(worst, full), max(worstTaxed, taxed)
	}
	if worst <= worstTaxed {
		return 0
	}
	if worst >= life && worstTaxed < life {
		return shieldLethalSave
	}
	return (st.w.LifeCostValue(life, min(worst, life)) - st.w.LifeCostValue(life, min(worstTaxed, life))) * engineTurns
}

// attackerPower is one opposing creature's power in attackTaxCastValue.
type attackerPower struct {
	power   int
	evasive bool
}

// reach is what it deals the bot attacking: all of it when evasive or when
// the bot has no creature, half otherwise, as attackReach counts.
func (a attackerPower) reach(blocked bool) int {
	if blocked && !a.evasive {
		return a.power / 2
	}
	return a.power
}
