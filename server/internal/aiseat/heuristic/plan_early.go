package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// plan_early.go gives the two-turn comparison (rocknow.go) two casts that
// are worth more the earlier they go (#6659, ADR 0136's amendment). It was
// only ever offered a mana source.
//
// Config.PlanDiscountTwoTurns weighs a permanent that makes a card the bot
// holds cheaper, and charges next turn's casts less when it is cast this
// turn. PlanCostCuts (plan_cost_cuts.go, #7614) puts a reducer first when
// that is what pays for the whole set this turn; judged-7797184a-450-s0
// had five mana, so Goreclaw, Terror of Qal Sisma left one, and the bot
// cast Phyrexian Hydra alone. Goreclaw now makes the Hydra {2} cheaper on
// the next turn.
//
// Config.PlanLandfallTwoTurns weighs a permanent with a landfall payoff
// while the bot still has a land to play this turn. Its price counts that
// land's trigger (landfallCastValue), so cast next turn it is worth that
// much less. Tatyova, Benthic Druid at +9.45 lost to Wurmcoil Engine at
// +9.51 as if both could wait equally well, and the turn's land drew
// nothing (judged-29aa56f7-757-s1).

// discountedBy charges each of pool what it costs once the casts in now
// have resolved: next turn's spells, under a permanent cast this turn. Only
// generic mana comes off (CR 118.7a).
func (p *Policy) discountedBy(now, pool []*planCandidate) {
	if !p.cfg.PlanDiscountTwoTurns {
		return
	}
	for _, c := range pool {
		n := 0
		for _, d := range now {
			if isPermanentSpell(d.card) {
				n += costCut(d.card, c.card)
			}
		}
		c.cost.generic = max(0, c.cost.generic-n)
	}
}

// twoTurnSetup reports whether c is a cast the two-turn comparison weighs
// though it makes no mana: one that makes a card the bot holds cheaper, or
// that sees this turn's land.
func (p *Policy) twoTurnSetup(st *state, c *planCandidate) bool {
	if st.seat == nil || !isPermanentSpell(c.card) {
		return false
	}
	if p.cfg.PlanDiscountTwoTurns {
		cheaper := func(o *protocol.CardView, tax int) bool {
			return o.InstanceID != c.card.InstanceID && !isLand(o) && costCut(c.card, o) > 0 &&
				parseManaCost(o.ManaCost, 0).generic+tax > 0
		}
		for i := range st.seat.Hand.Cards {
			if cheaper(&st.seat.Hand.Cards[i], 0) {
				return true
			}
		}
		for i := range st.seat.Command.Cards {
			o := &st.seat.Command.Cards[i]
			if cheaper(o, 2*st.seat.CommanderCasts[o.InstanceID]) {
				return true
			}
		}
	}
	return p.landfallThisTurn(st, c.card) > 0
}

// landfallThisTurn is the part of c's price that is this turn's land drop
// triggering it, lost if c is cast on a later turn. Zero with
// PlanLandfallTwoTurns off.
func (p *Policy) landfallThisTurn(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PlanLandfallTwoTurns {
		return 0
	}
	return p.landfallCastGain(st, c) * float64(st.landsThisTurn(c))
}

// lineCanWait reports whether every member of the turn's line (lineMask)
// that the order in mask leaves for next turn keeps its price a turn: a
// permanent that removes nothing. A removal spell is priced by the threat
// it answers now, as a sweep is by the board now (lineHoldsSweep), so
// neither kind of cast puts it off: in judged-c3ad5edc-1189-s2 Bite Down on
// the Adeline whose next swing kills the bot goes before Goreclaw.
func lineCanWait(cands []*planCandidate, lineMask, mask uint) bool {
	for i, c := range cands {
		if (lineMask&^mask)&(1<<i) == 0 {
			continue
		}
		if !isPermanentSpell(c.card) || len(decode[castParams](c.move.Params).Targets) > 0 ||
			(c.card.Purpose != nil && c.card.Purpose.EntersRemovesCreature > 0) {
			return false
		}
	}
	return true
}
