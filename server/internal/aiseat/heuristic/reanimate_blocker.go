package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// reanimate_blocker.go is #7071's Config.ReanimateBlocksLethal.
//
// A declared reanimation (TargetPurpose.Reanimates) prices the card at
// the creature it becomes, whoever owns the graveyard. In 3-seat 56307 A
// (round 10) the bot, at 16 life with 18 commander damage from a flying
// Aurelia, took back its own 9/9 Arvinox with The Eldest Reborn's
// chapter III over Lyra Dawnbringer in an opponent's graveyard (Lyra was
// priced at the flat 0.40 an undeclared pick of an opponent's card
// gets; the chapter now declares its reanimation). Arvinox cannot block
// a flier, and Aurelia's next hit killed the bot.
//
// So a reanimated creature that would be the bot's only creature able to
// block an opposing commander whose next hit is lethal
// (commanderLethalNext, the read removal's LethalClockFloor uses) adds
// that floor: it answers the same clock a removal of the commander
// would. A trampler is not answered by a chump, so the blocker must
// have toughness at least the attacker's power to count against one.

// reanimatedBlockerValue is what reanimating c adds as a blocker for a
// lethal commander, 0 with the config off or no such commander.
func (p *Policy) reanimatedBlockerValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ReanimateBlocksLethal || c == nil || !isCreature(c) || hasRestriction(c, "cant_block") {
		return 0
	}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me || !st.commanderLethalNext(p.cfg, a) {
			continue
		}
		if hasKeyword(a, "trample") && effectiveToughness(c) < combatPower(a) {
			continue
		}
		if !couldBlock(st, st.me, a, c) || st.canBlockAlready(a) {
			continue
		}
		return p.cfg.LethalClockFloor
	}
	return 0
}

// canBlockAlready reports whether a creature the bot controls, tapped or
// not, could block attacker a.
func (st *state) canBlockAlready(a *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller == st.me && isCreature(b) && couldBlock(st, st.me, a, b) {
			return true
		}
	}
	return false
}
