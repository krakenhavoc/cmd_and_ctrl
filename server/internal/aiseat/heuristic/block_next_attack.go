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
// swing kills whether it chumps or not (deadEitherWay), or when it would
// chump next turn for less (chumpsNowNotNext).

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
	lands, blockers := st.seatSwing(atk.Controller)
	return lands(blockers) >= life-through && lands(blockers-len(adding)) >= life-(through-saved)
}

// chumpsNowNotNext is Config.BlockChumpNow (#6791): with one opponent
// left, a creature card chumps now when it would have to chump next turn
// anyway and saves more life doing it now.
//
// In judged-ff7f3bc2-1933-s3 the bot is on 40, 27 is coming in, and the
// only untapped creatures are two 2/1s. The 13 life left is inside the
// next swing, but deadEitherWay did not hold: with all four creatures
// home and each stopping an attacker, 10 of that swing's 34 lands and the
// bot is on 3. The 2/1 kept home stops the fourth-biggest attacker, a 4/4;
// in front of The Ur-Dragon now it stops 10, and the same two turns leave
// 9 instead.
//
// It asks for three things: with the creature home, the next swing leaves
// the bot at BlockChumpLife or less, so the creature is a chump then too;
// chumping now leaves more life after both combats; and the creature is
// not part of a swing back that kills first. A commander is not spent.
func (p *Policy) chumpsNowNotNext(st *state, atk *protocol.CardView, adding []*protocol.CardView, life, through, saved int) bool {
	if !p.cfg.BlockChumpNow || st.view == nil || len(st.opps) != 1 {
		return false
	}
	for _, c := range adding {
		if c.IsCommander {
			return false
		}
	}
	lands, blockers := st.seatSwing(atk.Controller)
	home := life - through - lands(blockers)
	now := life - (through - saved) - lands(blockers-len(adding))
	if home > st.lifeBar(p.cfg.BlockChumpLife) || now <= home {
		return false
	}
	return !st.swingNeeds(atk.Controller, adding)
}

// swingNeeds reports whether the bot's next attack kills seat with the
// creatures in with, and not without them: every creature the bot
// controls, against the blockers seat has untapped now.
func (st *state) swingNeeds(seat string, with []*protocol.CardView) bool {
	def := st.evals[seat]
	if def == nil {
		return false
	}
	var all, rest []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		all = append(all, c)
		if !containsCard(with, c) {
			rest = append(rest, c)
		}
	}
	blockers := defenderBlockers(st, seat)
	return unblockedPower(st, seat, all, blockers) >= def.Life && unblockedPower(st, seat, rest, blockers) < def.Life
}

// seatSwing reads seat's next attack: every creature it controls. lands is
// what gets through when the biggest are each stopped by one of blockers
// creatures; blockers is how many creatures the bot has.
func (st *state) seatSwing(seat string) (lands func(blockers int) int, blockers int) {
	var swing []int
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		switch {
		case !isCreature(c):
		case c.Controller == st.me:
			blockers++
		case c.Controller == seat:
			swing = append(swing, max(combatPower(c), 0))
		}
	}
	slices.Sort(swing)
	lands = func(blockers int) int {
		n := 0
		for _, pw := range swing[:max(len(swing)-blockers, 0)] {
			n += pw
		}
		return n
	}
	return lands, blockers
}
