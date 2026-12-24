package heuristic

import (
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opponent_amps.go is #7073's Config.PriceOpponentAmps: removal at an
// opponent's damage amplifier (Purpose.DamageBonus, #6638) is also worth
// the damage it adds to that seat's attacks and pings at the bot.
//
// Only the bot's own casts read the declared bonus (damage_bonus.go), so
// an opposing Torbran, Thane of Red Fell was priced as its 2/4 body. In
// 3-seat 56701 A (round 8) Stroke of Midnight went to a Deekah at 3.292
// over Torbran at 3.246 beside Purphoros, and four Purphoros triggers at
// 4 each took the bot from 19 to 3 on the next turn.
//
// The extra damage counted is one turn's, as attack_tax_relief.go counts
// one combat: each of the controller's creatures that can attack, at its
// combat power with the bonus, connecting on engineCombatShare of turns
// and split over that seat's living opponents; and once each, the
// damage each opponent its creature-enter, cast and upkeep payoffs deal.
// It is priced at LifeCostValue from the bot's life, the scale a life
// payment is priced on, so the same bonus weighs more the lower it is.

// opponentAmpThreat is what removing opponent's amplifier c saves the
// bot in damage next turn, before RemovalConfidence and the boost.
func (st *state) opponentAmpThreat(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceOpponentAmps || !cfg.DamageAmplifiers || c == nil || c.Controller == st.me ||
		c.Unimplemented || c.Purpose == nil || c.Purpose.DamageBonus == nil || st.myEval == nil || st.view == nil {
		return 0
	}
	if c.Purpose.DamageBonus.OpponentsLifeOnOwnTurn && !cfg.OwnTurnLifeDoublers {
		return 0
	}
	amp := []*protocol.DamageBonusView{c.Purpose.DamageBonus}
	foes := 0
	for id, e := range st.evals {
		if id != c.Controller && e != nil && !e.Eliminated {
			foes++
		}
	}
	if foes == 0 {
		return 0
	}
	extra := 0.0
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != c.Controller || b.Unimplemented {
			continue
		}
		if isCreature(b) && !hasKeyword(b, "defender") && !hasRestriction(b, "cant_attack") && combatPower(b) > 0 {
			extra += float64(ampExtra(combatPower(b), b.Colors, amp)) * engineCombatShare / float64(foes)
		}
		for j := range b.AbilityRows {
			r := &b.AbilityRows[j]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			switch {
			case untypedEnterPayoff(pp) != nil:
				extra += float64(ampExtra(pp.CreatureEnterPayoff.DamageEachOpponent, b.Colors, amp))
			case pp.CastPayoff != nil:
				extra += float64(ampExtra(pp.CastPayoff.DamageEachOpponent, b.Colors, amp))
			case pp.Fires == "your_upkeep":
				extra += float64(ampExtra(pp.DamageEachOpponent, b.Colors, amp))
			}
		}
	}
	n := int(math.Ceil(extra))
	if n <= 0 {
		return 0
	}
	return st.w.LifeCostValue(st.myEval.Life, n)
}
