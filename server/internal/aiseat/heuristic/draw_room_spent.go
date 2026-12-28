package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_room_spent.go is Config.DrawRoomReadsSpentTurn (#9593): the play
// drawRoom (draw_value.go) adds to the room on the bot's own turn is
// counted only when the bot can still make one once the draw is paid for.
//
// drawRoom gave every own-turn draw one more card the bot plays before its
// cleanup: the land drop or a cast. With the land drop made and the draw
// paid with the turn's last mana, there is none. bot270's audit (48
// four-seat games, seeds 27000000–023 and 27010000–023) saw it twice in
// round 3: Read the Bones with a hand of seven, the land drop made and all
// three lands tapped for it, priced at two whole cards. Each cleanup
// discarded one: Exsanguinate on seed 27010022 (Murder was held for the
// opponents' turns and could no longer be cast), and Infernal Grasp, the
// removal the bot was holding, on seed 27000013. HoldUpMana weighed the
// held removal against the draw at its overstated price, and the draw won.
//
// So, with the switch on, the own turn's play is counted when the land
// drop is left (a drawn card may be the land), or when a card in hand or
// the command zone other than the draw itself fits the mana left after
// its cost (playLeftThisTurn's rule, return_hand_room.go). The rule is for
// a cast at sorcery speed. An instant or a flash card is left as it was:
// HoldUpMana prices it held for the end step before the bot's turn, an
// opponent's turn with its own plays (bot163-hold-up-1244: Intellectual
// Offering held over Arthur), and eot_draws.go holds it there. So is an X
// draw, whose X is not known here.

// ownTurnPlays is how many cards drawRoom expects the bot to play before
// its cleanup on its own turn, after casting self (nil for a draw that
// casts nothing).
func (st *state) ownTurnPlays(self *protocol.CardView) int {
	if !st.roomReadsSpentTurn || self == nil || st.seat == nil || st.landDropsLeft() > 0 {
		return 1
	}
	if st.mine[self.InstanceID] == nil || strings.Contains(strings.ToUpper(self.ManaCost), "{X}") ||
		isType(self, "instant") || hasKeyword(self, "flash") {
		return 1
	}
	left := st.myMana - manaValue(self.ManaCost, 0)
	if left <= 0 {
		return 0
	}
	if st.castWithinBut(self.InstanceID, left) {
		return 1
	}
	return 0
}

// castWithinBut reports whether a nonland card in hand or the command zone
// other than id costs mana or less (a commander with its tax).
func (st *state) castWithinBut(id string, mana int) bool {
	fits := func(c *protocol.CardView, tax int) bool {
		return c.InstanceID != id && !isLand(c) && manaValue(c.ManaCost, 0)+tax <= mana
	}
	for i := range st.seat.Hand.Cards {
		if fits(&st.seat.Hand.Cards[i], 0) {
			return true
		}
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		if fits(c, 2*st.seat.CommanderCasts[c.InstanceID]) {
			return true
		}
	}
	return false
}
