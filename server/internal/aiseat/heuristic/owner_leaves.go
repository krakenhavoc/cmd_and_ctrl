package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// owner_leaves.go is #7022's Config.ReanimateLeavesWithOwner: a card an
// opponent owns, reanimated by the bot, leaves the game with that
// opponent (CR 800.4a: when a player leaves the game, all objects that
// player owns leave too).
//
// reanimationValue prices the permanent a pick becomes, whoever owns the
// graveyard (#3161). In the data18 round (52012 B, turn 27) the bot cast
// Reanimate on baseline2's Consecrated Sphinx, paying 6 life, then swung
// all-in at baseline2 at 5 life and killed it: the Sphinx left with its
// owner, and the bot died the next turn at -1. In 52007 B it did the same
// with current0's Tireless Tracker.
//
// With the flag the pick is worth nothing when its owner dies to the
// bot's swing this turn: the bot's turn before attackers, and lethalPush
// (the board's overflow through the owner's blockers, commander damage
// and poison) says the swing kills that seat.

// ownerDiesThisTurn reports whether c, a card in a graveyard, is owned
// by an opponent the bot's attack this turn kills.
func (p *Policy) ownerDiesThisTurn(st *state, c *protocol.CardView) bool {
	if c == nil || c.Owner == "" || c.Owner == st.me || !st.myTurn {
		return false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" && st.step != "upkeep" && st.step != "draw" {
		return false
	}
	e := st.evals[c.Owner]
	if e == nil || e.Eliminated {
		return false
	}
	return p.lethalPush(st, e)
}
