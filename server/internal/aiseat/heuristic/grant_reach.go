package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// grant_reach.go is Config.GrantsNeedAnAttack (#7209): a pump or evasion grant
// until end of turn is worth the attack it adds only at a seat the creature
// can still attack once the grant is paid for.
//
// pumpAttackGain priced the attack the grant adds at every opponent, so
// three kinds of grant were bought for an attack that could not happen.
// The endgame1 games found 38 precombat attack grants in 88 that the
// target then did not attack with (111 four-seat games on develop
// 26468e061):
//
//   - The grant's own {T} taps its target. Merfolk Sovereign's "{T}: Target
//     Merfolk creature can't be blocked this turn" aimed at the Sovereign
//     itself (seeds 210706 round 8, 211000 round 9).
//   - The seat is barred to the creature: Orzhov Advokist's rider, Promise
//     of Loyalty, Xantcha (CardView.AttackTargetRestrictions). Rogue's
//     Passage spent {4} on a Hangarback Walker that could not attack the
//     only opponent left (210606 round 21; 210604 rounds 17 and 18).
//   - The seat charges an attack tax the mana left after the grant cannot
//     pay (CR 508.1h: Propaganda, Ghostly Prison, Sphere of Safety). Sunhome,
//     Fortress of the Legion's {2}{R}{W} double strike was bought in five
//     turns of seed 211001 (rounds 15–20) heads-up against group hug behind
//     Sphere of Safety, and no creature attacked in three of those turns.
//
// With the switch, pumpAttackGain skips a creature the move's own cost taps,
// and a seat the creature may not attack or whose tax (seatAttackTax, a tax
// of an unread {X} counted as unpayable) is more than the bot's untapped
// mana less the grant's mana cost; a creature already attacking has paid.
// The grant's cost is known only for an activation (moves.go sets
// st.grantPay around its target pricing); the other callers read the mana
// as it is. Off, the arena's `heuristic-grantsanywhere`, every seat counts,
// as before.

// grantPay is the cost of the activation whose picks are being priced.
type grantPay struct {
	// taps is the instance whose {T} the cost pays: the row's source.
	taps string
	// mana is what the cost spends of the bot's untapped mana: its mana
	// value, and one more when the {T} taps a mana source.
	mana int
}

// grantPayOf is the cost of activating row of src.
func grantPayOf(src *protocol.CardView, row *protocol.ActivatedAbilityView, x int) *grantPay {
	if src == nil || row == nil {
		return nil
	}
	g := &grantPay{mana: manaValue(row.ManaCost, x)}
	if row.TapCost {
		g.taps = src.InstanceID
		if len(src.ManaAbilities) > 0 {
			g.mana++
		}
	}
	return g
}

// grantTapsIt reports whether the activation being priced taps c to pay.
func (p *Policy) grantTapsIt(st *state, c *protocol.CardView) bool {
	return p.cfg.GrantsNeedAnAttack && st.grantPay != nil && c != nil && st.grantPay.taps != "" && st.grantPay.taps == c.InstanceID
}

// grantReaches reports whether c, not yet attacking, can still attack seat
// def this turn once the grant being priced is paid for.
func (p *Policy) grantReaches(st *state, c *protocol.CardView, def string) bool {
	if !p.cfg.GrantsNeedAnAttack || c == nil || c.AttackingTarget != "" {
		return true
	}
	if slices.ContainsFunc(c.AttackTargetRestrictions, func(r protocol.AttackTargetRestrictionView) bool { return r.Player == def }) {
		return false
	}
	tax, known := st.seatAttackTax(def)
	if known && tax <= 0 {
		return true
	}
	if !known {
		return false
	}
	spare := p.spareMana(st)
	if st.grantPay != nil {
		spare -= st.grantPay.mana
	}
	return spare >= tax
}
