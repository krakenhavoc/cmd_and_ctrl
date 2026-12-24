package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_evasive_swing.go is Config.BlockEvasiveSwing (#6791): the next
// swing's evasion counts before a creature card is kept home from a chump.
//
// deadEitherWay (block_next_attack.go) lets each of the bot's creatures
// stop one attacker of the next swing, whatever it is. In
// judged-e623cdb3-1421-s2 the bot is on 34 with a 10/11 and a 13/13 flier
// attacking, and has eight Squirrels, a 10/10 on the ground and one flier.
// By that count fifteen bodies stop the whole next swing, so the 4/4 flier
// stayed home and the bot went to 11, inside the 25 power of fliers across
// the table that its one flier cannot hold.
//
// With the switch on, a creature card chumps when, kept home, it does not
// save the bot: the swing that gets past the bot's creatures, each stopping
// only what it can block (unblockedPower), kills at the life this combat
// leaves. As in deadEitherWay, only with one opponent left, since with more
// the next swing may go elsewhere. A creature the bot's own next attack
// needs for the kill stays home. It refines BlockDeadEitherWay and does
// nothing with that switch off.

// evasiveSwingKills reports whether the attacking player's next swing kills
// the bot at the life this combat leaves with the creatures in adding kept
// home to block it.
func (p *Policy) evasiveSwingKills(st *state, atk *protocol.CardView, adding []*protocol.CardView, life, through int) bool {
	if !p.cfg.BlockEvasiveSwing || !p.cfg.BlockDeadEitherWay || st.view == nil || len(st.opps) != 1 {
		return false
	}
	var swing []*protocol.CardView
	for _, c := range st.creaturesOf(atk.Controller) {
		if !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack") {
			swing = append(swing, c)
		}
	}
	return unblockedPower(st, st.me, swing, st.creaturesOf(st.me)) >= life-through && !st.swingNeeds(atk.Controller, adding)
}

// creaturesOf is every creature seat controls, tapped or not: what it can
// attack or block with once it has untapped.
func (st *state) creaturesOf(seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == seat && isCreature(c) {
			out = append(out, c)
		}
	}
	return out
}
