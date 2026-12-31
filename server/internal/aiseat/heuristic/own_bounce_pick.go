package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_bounce_pick.go extends Config.BounceTriggerSparesOwn (#9585) from a
// bounce trigger's pick to every declared bounce's (data192): a cast, an
// activated row or a chosen mode that declares RemovesByBounce, aimed at
// a permanent of the bot's own or its teammate's, costs what the bounce
// takes (ownBounceLoss), not the flat OwnPermanentTarget a pump gets.
//
// Teferi, Time Raveler's −3 ("Return up to one target artifact, creature,
// or enchantment to its owner's hand. Draw a card.") declares Draws 1 and
// RemovesByBounce. With no opposing permanent to take, each pick of the
// bot's own scored +0.40 over the bare draw, and the first listed went:
// atraxa-superfriends returned its commander Atraxa, Praetors' Voice
// twice in one game and cast it again for four mana, summoning sick
// (seed 19211006, round 16, seq 3033 and 3296). With the switch the −3
// draws and takes nothing, and a pick of the bot's own ranks by its
// recast: a token for good, a land its drop, else its mana, its counters
// and a turn of its attack.
//
// A permanent the stack already removes, or one in combat, keeps the old
// price: returning it to hand is how it is saved, and that is priced
// elsewhere (#7206's salvage).

// ownBouncePick is the bounce price of the bot's own or its teammate's
// permanent c, marked as a declared bounce's pick. ok is false for anyone
// else's permanent, with the switch off, or for a permanent the bounce
// may be saving.
func (st *state) ownBouncePick(cfg Config, c *protocol.CardView) (float64, bool) {
	if !cfg.BounceTriggerSparesOwn || c == nil || !(c.Controller == st.me || st.mateCard(c)) {
		return 0, false
	}
	if st.doomedOnStack(c, cfg.PriceStackRemoval, cfg.AbilitiesOnStack) || inCombatNow(st, c) {
		return 0, false
	}
	return -st.ownBounceLoss(cfg, c), true
}
