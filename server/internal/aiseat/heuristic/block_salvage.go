package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_salvage.go is #7235's second slice: two things a block is worth
// that decideBlock did not count, so it answered "No blocks".
//
// Config.BlockSpendsSaves: a lone new blocker the block loses is charged
// in full (blockLossValue, cardTradeCost) though the bot can keep most of
// what it is worth.
//
//   - Its own free sacrifice. Sakura-Tribe Elder in front of Kaust (2/2)
//     was charged the whole Elder (judged-0e1a1700-1397-s0). The attacker
//     stays blocked when the Elder leaves combat (CR 509.1h), and the bot
//     does sacrifice a blocker that is losing its combat (losingCombat),
//     so it is priced as a creature whose death pays is (blockerLoss,
//     tradedCards): its body less what the row pays, and no card traded.
//     Not against trample, nor when the block kills the attacker: the
//     sacrificed blocker deals no damage.
//   - An instant in hand. heldGrantSaves (#6637) reads only the bot's
//     permanents, so Startled Relic Sloth (4/4) did not block a 4/2 Goblin
//     Army with Divine Resilience and its mana ready
//     (judged-4945f50a-1980-s1). The block costs the card, Weights.Hand,
//     instead of the blocker. Only for a block that kills the attacker,
//     so that no card is spent to save a chump.
//
// Config.BlockStopsHits: an attacker's "deals combat damage to a player"
// triggers are worth to the bot, when a block stops them, what the attack
// side pays for the bot's own (hitTriggerValue, #7351): Orochi
// Soul-Reaver's Treasure and manifest, in front of a 4/4 that trades with
// it (judged-34cf072f-1598-s2). Counted only for a block that kills the
// attacker or loses no blocker, so it never pays for a chump.

// blockSalvage is what a block that adds `adding` to atk's blockers is
// worth beyond decideBlock's other terms, and what to add to its reason.
func (p *Policy) blockSalvage(st *state, atk *protocol.CardView, have, gang, adding, kept []*protocol.CardView, desperate bool) (float64, string) {
	v, why := 0.0, ""
	if h := p.stoppedHits(st, atk, have, gang, kept); h > 0 {
		v += h
		why += ", stops its hit trigger"
	}
	if len(adding) != 1 || len(kept) > 0 || !p.cfg.BlockSpendsSaves {
		return v, why
	}
	if !containsCard(p.blockLosses(st, atk, gang), adding[0]) {
		// #8583 (pump_block_kill.go): a lone blocker that lives anyway,
		// made a kill by a pump in hand.
		if p.cfg.PumpKillsAfterBlocks && len(have) == 0 && !gangKills(atk, gang) {
			if kv, ok := p.pumpKillValue(st, atk, adding[0]); ok {
				if s := kv - st.w.Hand; s > 0 {
					return v + s, why + ", kills with a pump in hand"
				}
			}
		}
		return v, why
	}
	lost := p.blockLossValue(st, atk, gang) - p.blockLossValue(st, atk, have) + p.cardTradeCost(st, atk, gang, have, desperate)
	if yield := p.selfSacrificeYield(st, adding[0]); yield > 0 && !gangKills(atk, gang) && !hasKeyword(atk, "trample") {
		body := min(st.w.CombatValue(st.baseCard(adding[0])), p.blockerLoss(st, adding[0]))
		if s := lost - max(body-yield, 0); s > 0 {
			return v + s, why + ", cashed in by its own sacrifice"
		}
	}
	if s := lost - st.w.Hand; s > 0 && gangKills(atk, gang) && !gangKills(atk, have) && p.handGrantSaves(st, atk, adding[0]) {
		return v + s, why + ", saved by a spell in hand"
	}
	// #8565 (Config.BlockPumpKills, block_pump_kill.go): a pump that
	// saves the blocker and makes the kill.
	if len(have) == 0 && !gangKills(atk, gang) {
		if kv, ok := p.pumpKillValue(st, atk, adding[0]); ok {
			if s := lost + kv - st.w.Hand; s > 0 {
				return v + s, why + ", kills with a pump in hand"
			}
		}
	}
	return v, why
}

// selfSacrificeYield is the most a row of b that costs nothing but
// sacrificing b pays the bot: its declared purpose, and at least a card
// (Weights.Hand, diesRowCredit's price) when it draws, searches out or
// puts down one.
func (p *Policy) selfSacrificeYield(st *state, b *protocol.CardView) float64 {
	if b.Unimplemented {
		return 0
	}
	best := 0.0
	for i := range b.ActivatedAbilities {
		r := &b.ActivatedAbilities[i]
		if !r.SacrificeSelf || r.TapCost || r.SorcerySpeed || r.TimingClosed || r.CantActivate != "" || r.ManaCost != "" ||
			r.EnergyCost > 0 || r.CrewCost > 0 || r.TargetMode != "" || r.Purpose == nil {
			continue
		}
		cost := *r
		cost.SacrificeSelf = false
		if !rowCostsOnlyManaAndTaps(&cost) {
			continue
		}
		var ps purposeSet
		ps.add(r.Purpose)
		y := p.purposeValue(st, ps, 0, nil, false)
		if y > 0 && (ps.lands > 0 || ps.draws > 0 || ps.tutors > 0) {
			y = max(y, st.w.Hand)
		}
		best = max(best, y)
	}
	return best
}

// handGrantSaves reports whether an instant in the bot's hand that its
// open mana pays for keeps blocker b alive where it would block atk. One
// spell saves one blocker, so none is counted on while a blocker already
// declared is losing its combat.
func (p *Policy) handGrantSaves(st *state, atk, b *protocol.CardView) bool {
	if !p.cfg.GrantCombatSaves || st.seat == nil {
		return false
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.BlockingTarget != "" {
			if _, _, dies := combatDeath(st, c); dies {
				return false
			}
		}
	}
	var units []manaUnit
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !instantSpeed(c) || c.CantCast != "" || c.Unimplemented || c.Purpose == nil || c.Purpose.Targets == nil || len(*c.Purpose.Targets) != 1 {
			continue
		}
		e := (*c.Purpose.Targets)[0]
		if e.UntilEndOfTurn != targetBenefit || e.Pump == nil || !grantOutlasts(b, e.Pump, []*protocol.CardView{atk}, p.grantDamage(atk)) {
			continue
		}
		if c.LegalTargets == nil || !slices.Contains(c.LegalTargets.Cards, b.InstanceID) {
			continue
		}
		if units == nil {
			units = st.manaAvailable(p.manaModel(st))
		}
		if canPay(units, parseManaCost(c.ManaCost, 0)) {
			return true
		}
	}
	return false
}

// stoppedHits is what atk's combat damage triggers would have paid its
// controller, when this block is what stops them.
func (p *Policy) stoppedHits(st *state, atk *protocol.CardView, have, gang, kept []*protocol.CardView) float64 {
	if !p.cfg.BlockStopsHits || atk.Unimplemented || !st.atUs(atk.AttackingTarget) || p.blockConnects(atk, have) <= 0 || p.blockConnects(atk, gang) > 0 {
		return 0
	}
	if !gangKills(atk, gang) {
		for _, c := range p.blockLosses(st, atk, gang) {
			if !containsCard(kept, c) {
				return 0
			}
		}
	}
	// ninjutsu.go's reading: a Ninja's triggered row is its hit trigger,
	// unless a row declares the hit, as Shredder's halving does beside an
	// attack trigger that is not one.
	ninja := hitTriggers(atk) > 0 && !slices.ContainsFunc(atk.AbilityRows, func(r protocol.AbilityRowView) bool {
		return r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player"
	})
	v := 0.0
	for i := range atk.AbilityRows {
		r := &atk.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		switch {
		case r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player":
			// A halving hit is life, which hv.saved has counted.
			once := st.firingValue(p.cfg, r.Purpose)
			if r.Purpose.PerOpponent {
				once *= float64(st.liveOpponentsOf(atk.Controller))
			}
			v += max(once, 0)
		case ninja && !r.Dies && (r.Purpose == nil || r.Purpose.Fires == ""):
			v += st.w.Hand
		}
	}
	return v
}
