package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_value.go: a block priced by what the cards in it are worth, not
// only by their bodies (#6611, Config.BlockTradesByCard).
//
// decideBlock priced both sides of a block by CombatValue, the body
// alone. So a 2/2 Thopter token would not trade with Selfless Spirit
// (2/1 flying, a card), a 1/1 Thopter token would not trade with Third
// Path Iconoclast (2/1, an engine), and Doomed Traveler would not chump
// a 3/3 Ooze though its death makes a 1/1 flying Spirit: three judged
// windows a strong player blocks in. With the switch on:
//
//   - the attacker a block kills is worth the larger of its body and
//     its board value (permanentValue), which counts its ability rows:
//     killing an engine is worth more than killing its stats;
//   - a blocker the bot loses that is a nontoken creature costs the
//     larger of its body and its board value, so a utility creature
//     (Oracle of Mul Daya) is not traded for a vanilla body at high
//     life;
//   - a creature token costs Config.TokenLossShare of its body: it is
//     no card, and the decks that make tokens make more;
//   - a creature with a row that triggers when it dies
//     (AbilityRowView.Dies) costs its body less a drawn card
//     (Weights.Hand), never below zero: its abilities are not lost but
//     cashed, and its death pays something back.
//
// #4316's rule, no chump at a comfortable total, is untouched: a block
// that kills nothing still has to save more life than the blocker
// costs.

// blockKillValue is what killing the attacker atk in a block is worth.
func (p *Policy) blockKillValue(st *state, atk *protocol.CardView) float64 {
	atk = p.spentEntersDropped(st.baseCard(atk))
	if p.damageSacrifices(atk) {
		// #7727 (damage_sacrifices.go): damage is never dealt to it.
		return 0
	}
	v := st.w.CombatValue(atk)
	if p.cfg.BlockTradesByCard {
		v = max(v, st.permanentValue(atk))
	}
	if p.cfg.BlockKillsYield {
		// #7141: and what its engine rows would keep yielding its
		// controller, as a removal target counts (opposing_yield.go).
		v += st.opposingYield(p.cfg, atk)
	}
	// #7725 (block_halvers.go): the cards its controller's clamp draws.
	return v - p.killDrawsCharge(st, atk)
}

// blockerLoss is what the bot loses when its blocker c dies.
func (p *Policy) blockerLoss(st *state, c *protocol.CardView) float64 {
	r := st.reads()
	if r == nil {
		return p.blockerLossNow(st, c) + st.ownHeldValue(p.cfg, c)
	}
	v, ok := r.loss[c]
	if !ok {
		// #8317 (held_steals.go): and the card a holder of the bot's
		// holds.
		v = p.blockerLossNow(st, c) + st.ownHeldValue(p.cfg, c)
		r.loss[c] = v
	}
	return v
}

// blockerLossNow is blockerLoss, priced afresh.
func (p *Policy) blockerLossNow(st *state, c *protocol.CardView) float64 {
	c = p.grownBody(p.spentEntersDropped(st.baseCard(c))) // #7730 (size_growth.go)
	v := st.w.CombatValue(c)
	if !p.cfg.BlockTradesByCard {
		return st.sweptNextTurn(c, v)
	}
	// #7724 (Config.BlockEarthbendReturns): an earthbent land comes back.
	if ev, ok := p.earthbendBlockerLoss(st, c, v); ok {
		return st.sweptNextTurn(c, ev)
	}
	if diesRow(c) {
		// The row pays out as it dies: the body is lost, its abilities
		// are cashed, and what they pay is worth about a card.
		v = max(v-p.diesRowCredit(st, c), 0)
	} else if p.cashedInGraveyard(st, c) {
		// #7141 (Config.BlockLossPaysBack): Brawn works from there.
		v = max(v-st.w.Hand, 0)
	} else if !c.IsToken || c.IsCommander {
		v = max(v, st.permanentValue(c))
	}
	// #7732 (Config.BlockPricesManaCreatures): and the mana it makes.
	v += p.blockerManaLoss(st, c)
	if c.IsToken && !c.IsCommander {
		v *= p.cfg.TokenLossShare
	}
	return st.sweptNextTurn(c, v)
}

// blockLossValue is lossValue with each lost blocker priced by
// blockerLoss.
// A blocker in kept is not lost (#6637: a grant the bot holds saves it).
func (p *Policy) blockLossValue(st *state, atk *protocol.CardView, blockers []*protocol.CardView, kept ...*protocol.CardView) float64 {
	if !p.cfg.BlockTradesByCard {
		return st.lossValue(atk, blockers)
	}
	lost := p.blockLosses(st, atk, blockers)
	kills := gangKills(atk, blockers)
	// #7726 (size_growth.go): the counters a wither or infect attacker
	// leaves on a blocker that lives.
	v := p.witherCost(st, atk, blockers, lost, kept)
	// #7727 (damage_sacrifices.go): the permanents its controller
	// sacrifices instead of the attacker being dealt the damage.
	v -= p.damageSacrificeValue(st, atk, blockers)
	for _, blk := range lost {
		if containsCard(kept, blk) {
			continue
		}
		l := p.blockerLoss(st, blk)
		if hasKeyword(atk, "deathtouch") {
			l *= 1.25
		}
		// block_commander_recast.go: and the recast of my own commander
		// spent on a block that does not kill.
		if !kills {
			l += st.sweptNextTurn(blk, p.blockCommanderRecast(st, blk))
		}
		// #6796 (Config.BlockDeathCredits): what my death payoffs pay
		// for it.
		v += p.netDeathLoss(blk, l, p.sweptDeathCredit(st, blk, p.ownDeathCredit(st, blk)))
	}
	return v
}

// diesRow reports whether c has a row that triggers when it dies.
func diesRow(c *protocol.CardView) bool {
	if c.Unimplemented {
		return false
	}
	for _, r := range c.AbilityRows {
		if r.Dies {
			return true
		}
	}
	return false
}
