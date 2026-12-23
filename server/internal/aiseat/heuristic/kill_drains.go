package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_drains.go is Config.PriceKillDrains (#6917): a kill of one
// opposing creature is charged what its death drains from the bot.
//
// #6712 (sweep_drains.go) prices a sweep by the opponents' death drains
// its deaths set off; a one-target kill had no such price. In #3615's
// round 13 lost games the bot pinged three creatures with Niv-Mizzet,
// Parun into Falkenrath Noble doubled by Teysa Karlov (26 life to 1, then
// the next ping killed it, C 13011 sw round 7), fought Reveillark under
// two Blood Artist-style drains with its only creature (C 13007 sw), and
// Bolted a Frog Lizard into the drains at 10 life (C 13002 sw).
//
// With the switch on, a pick that kills an opposing creature (a removal
// pick with no damage entry, or one whose declared damage kills it, a
// fight it wins, a trigger's ping) is charged killDrainLoss: for every
// opposing death_payoff row on the battlefield that sees the death (its
// controller's creature, or any creature's for a row that fires on every
// death), the each-opponent loss and damage, and the target drain when
// the bot is the opponent closest to dead, times one plus that
// controller's death_extra_triggers; and the victim's own declared "when
// this dies" drain (Fires self_dies: Kokusho). That is #6712's reading of
// the same rows. The pick pays LifeCostValue of the loss, and a loss
// that is the bot's life (below LifeFloor) refuses it.

// killDrainLoss is the life the opponents' declared death drains take
// from the bot when opposing creature victim dies.
func (st *state) killDrainLoss(victim *protocol.CardView) int {
	if victim == nil || st.view == nil || victim.Controller == st.me || !isCreature(victim) {
		return 0
	}
	bf := st.view.Battlefield.Cards
	extra := map[string]int{}
	for i := range bf {
		if bf[i].Controller != st.me {
			extra[bf[i].Controller] += deathExtraTriggers(&bf[i])
		}
	}
	loss := 0
	for i := range bf {
		c := &bf[i]
		if c.Controller == st.me {
			continue
		}
		for _, r := range deathDrainRows(c) {
			if !r.any && c.Controller != victim.Controller {
				continue
			}
			per := r.each
			if r.target > 0 && st.closestToDeadFor(c.Controller, st.me) {
				per += r.target
			}
			loss += per * (1 + extra[c.Controller])
		}
	}
	return loss + st.selfDiesDrain(victim, st.me)*(1+extra[victim.Controller])
}

// killDrainCost is what the death drains of the opposing creatures the
// picks kill cost the bot at its life, and whether the move must be
// refused because they would kill it. kills reports whether the pick of
// card id kills it.
func (p *Policy) killDrainCost(st *state, targets []targetRef, kills func(t targetRef, c *protocol.CardView) bool) (float64, bool) {
	if !p.cfg.PriceKillDrains {
		return 0, false
	}
	loss := 0
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) || !kills(t, c) {
			continue
		}
		loss += st.killDrainLoss(c)
	}
	if loss <= 0 {
		return 0, false
	}
	life := st.myLife()
	if life-loss < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, loss), false
}

// entryKills reports whether a pick whose declared entry is e kills
// opposing creature c, as the pick prices it: a declared damage that is
// lethal (damageCardValue), or a plain removal pick with no entry, or
// one whose only declaration is the token its controller gets back
// (Generous Gift, Beast Within; Swords to Plowshares' life and Path to
// Exile's land mark an exile). An indestructible creature is not destroyed (CR
// 702.12b). A pick that pumps, shrinks until end of turn or touches a
// graveyard is not read as a death.
func entryKills(e *protocol.TargetPurposeView, c, source *protocol.CardView) bool {
	if e != nil && e.Damage > 0 {
		return damageKills(source, c, e.Damage)
	}
	if hasKeyword(c, "indestructible") {
		return false
	}
	if e == nil {
		return true
	}
	// Swords to Plowshares' life and Path to Exile's land come with an
	// exile, which is no death.
	if r := e.Returns; r == nil || r.LifeEqualToPower || r.Lands > 0 {
		return false
	}
	return e.Pump == nil && e.UntilEndOfTurn == "" && e.Lasting == "" &&
		e.Draws == 0 && e.Tokens == 0 && e.LifeGain == 0 && e.LifeLoss == 0 && !e.Exiles && !e.Reanimates
}
