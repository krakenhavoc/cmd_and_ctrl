package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goad_heads_up.go is Config.HeadsUpGoadNeedsHold (bot132): heads-up, a
// goad sends its creature's attack at the bot.
//
// A goaded creature attacks a player other than its goader if able; with
// the bot the only opponent left, it attacks the bot. goad_rows.go and
// mass_goad.go still gave such a goad its tap share, the blocker the
// attack taps, as though the attack were the price of nothing. In bot132's
// seed 1320100 game 2 (otc-most-wanted against mkc-blame-game, heads-up
// from round 12) both seats goaded every turn: heuristic0 paid {3} and
// Laser Screwdriver five times to send the opponent's best creature at
// itself, and Laurine, at 13, sacrificed Sol Ring to goad Giggling
// Skitterspike, whose attack trigger took her to 6.
//
// With the switch on, heads-up, a goad is worth its tap share only on a
// creature whose attack one of the bot's creatures holds (blocks and
// kills it, or survives it) on its controller's turn: one the bot can't
// hold is an attack it takes, which the tap does not pay for. Before the
// bot's own attacks, a creature that may attack does not count as home. With two or more
// opponents left nothing changes.

// holdsAttack reports whether one of the bot's creatures will be home to
// block c on its controller's turn, and either kill it or survive it. Before
// the bot's own attacks are declared, a creature that may still attack
// counts only with vigilance, or when it can't attack this turn.
func (st *state) holdsAttack(c *protocol.CardView) bool {
	attacksYet := false
	if st.myTurn {
		switch st.step {
		case "untap", "upkeep", "draw", "precombat_main", "begin_combat", "beginning_of_combat":
			attacksYet = true
		}
	}
	for i := range st.view.Battlefield.Cards {
		m := &st.view.Battlefield.Cards[i]
		if m.Controller != st.me || !isCreature(m) || m.Tapped {
			continue
		}
		if attacksYet && !m.SummoningSick && !hasKeyword(m, "vigilance") && !hasKeyword(m, "defender") && !hasRestriction(m, "cant_attack") {
			continue
		}
		if couldBlock(st, st.me, c, m) && (kills(m, c) || !kills(c, m)) {
			return true
		}
	}
	return false
}
