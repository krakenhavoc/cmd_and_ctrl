package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_next_attack.go is Config.BlockNextAttack (#6791): spare tokens
// chump when the life this combat leaves is inside the next attack.
//
// decideBlock prices saved damage at the steep desperate rate only when
// the combat itself takes the bot to BlockChumpLife or below. At 53 life
// against ten attackers with 44 power unblocked it read the combat as
// survivable and priced each further chump at the token it costs against
// MarginalLife at 53, so it stopped after three chumps with twenty Warrior
// tokens home (#6791, Dn-9027 / judged-422b22be-2040-s3). The 9 life it
// kept was dead to the same attackers' next swing, and in the game to
// their death and lifegain triggers the same turn.
//
// With the switch on, when the life left after this combat is no more
// than the power now attacking the bot, a block whose new blockers are
// all creature tokens (not a commander) prices the damage it saves as a
// desperate block does (desperateSaved, on the life curve). A creature
// card still chumps only under BlockChumpLife's rule, or when the next
// swing kills whether it chumps or not (deadEitherWay).

// nextAttackLethal reports whether the life left after this combat,
// life less through, is no more than the combat power of incoming.
func (p *Policy) nextAttackLethal(life, through int, incoming map[string]*protocol.CardView) bool {
	if !p.cfg.BlockNextAttack {
		return false
	}
	power := 0
	for _, c := range incoming {
		power += combatPower(c)
	}
	return life-through <= power
}

// allSpareTokens reports whether every creature in cs is a token that is
// not a commander.
func allSpareTokens(cs []*protocol.CardView) bool {
	for _, c := range cs {
		if !c.IsToken || c.IsCommander {
			return false
		}
	}
	return len(cs) > 0
}

// deadEitherWay is Config.BlockDeadEitherWay (#6791, owner decision
// 2026-12-22): the attacking player's next swing kills the bot whether
// the creatures in adding chump now or stay home to block it. The card
// kept is then worth nothing, and the life it saves is the resource left
// (judged-96678cbd-1268-s1: 25 life, Tireless Tracker for 15 now and 40
// power on that board next turn).
//
// Only with one opponent left: with more, the next swing may go at another
// seat (judged-23fddf44-1781-s2 keeps Syr Konrad out of such a block).
//
// The swing is every creature the attacking player controls, less the
// biggest that the bot's creatures, one each, can stop.
func (p *Policy) deadEitherWay(st *state, atk *protocol.CardView, adding []*protocol.CardView, life, through, saved int) bool {
	if !p.cfg.BlockDeadEitherWay || st.view == nil || len(st.opps) != 1 {
		return false
	}
	return st.swingAfter(atk.Controller, nil) >= life-through && st.swingAfter(atk.Controller, adding) >= life-(through-saved)
}

// swingAfter is the damage seat's next swing lands on the bot once the
// creatures in gone have died: every creature the seat controls, less the
// biggest that the bot's creatures, one each, can stop.
func (st *state) swingAfter(seat string, gone []*protocol.CardView) int {
	var swing []int
	blockers := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c) || containsCard(gone, c):
		case c.Controller == st.me:
			blockers++
		case c.Controller == seat:
			swing = append(swing, max(combatPower(c), 0))
		}
	}
	slices.Sort(swing)
	n := 0
	for _, pw := range swing[:max(len(swing)-blockers, 0)] {
		n += pw
	}
	return n
}
