package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tap_dying_blocker.go is Config.TapSpendsDyingCreatures (#8485): a
// creature that dies to this combat's damage gives up no later block by
// tapping.
//
// tapKeepExtra (#6791) charges an activation the defence its tapped
// creatures leave until the bot's next untap, and tapCreatureCost the
// flat tappedBlocker. Neither asked whether the creature would be there
// to block at all. In seed 1763000 (seq 1412) Mother of Runes chumped
// Adeline at 5 life, a block priced "saved by a grant" (#6637,
// heldGrantSaves); her own protection from white was then charged
// −107 as "taps blockers it needs at home", the bot passed, and she
// died. In seed 1763008 (seq 1166) she blocked a 1/1 token and died to it
// the same way, charged −9.70.
//
// With the switch on, a creature of the bot's that combatDeath says dies
// to the combat damage still to come (the declare-blockers and
// first-strike-damage steps, as combatGrantSave reads them) loses no
// block when it taps: dead or tapped, it is not home for the next
// attack, and when the activation is what saves it, the tap is what keeps
// it at all. untapsBeforeNextBlock (#8010) is the other creature that
// loses no block; tapLosesNoBlock asks both.

// diesThisCombat reports whether the bot's creature c dies to the combat
// damage still to be dealt this turn.
func (p *Policy) diesThisCombat(st *state, c *protocol.CardView) bool {
	if !p.cfg.TapSpendsDyingCreatures || c == nil || c.Controller != st.me || !isCreature(c) {
		return false
	}
	switch st.step {
	case "declare_blockers", "first_strike_damage":
	default:
		return false
	}
	_, _, dies := combatDeath(st, c)
	return dies
}

// tapLosesNoBlock reports whether tapping c now costs the bot no later
// block: it untaps before that block (untapsBeforeNextBlock), or it dies
// in this combat (diesThisCombat).
func (p *Policy) tapLosesNoBlock(st *state, c *protocol.CardView) bool {
	return p.untapsBeforeNextBlock(st, c) || p.diesThisCombat(st, c)
}
