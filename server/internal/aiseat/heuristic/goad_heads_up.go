package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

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

// Config.HeadsUpGoadPicks (bot210, #7627) carries the same reading to a
// trigger's goad pick, which goadTargetsValue prices by the whole body it
// turns away. Heads-up it turns nothing away, so a goad-only pick the bot
// doesn't hold is worth nothing. When the same clause says the pick can't
// block this turn (Puppet Master, String Puller), that rider keeps the
// body's price only on a creature that could still block this turn. In
// judged53's judged-b5113989-2648-s3 (seed 7853602, round 13) the bot's
// 28/28 flying Havoc Eater attacked the last opponent's Karn, and the goad
// went to a tapped Hazel of the Rootbloom (the biggest body) rather than
// The Odd Acorn Gang, the one untapped reach creature that could block it.

// headsUpWith reports whether controller is the bot's only opponent left.
func (st *state) headsUpWith(controller string) bool {
	for _, s := range st.view.Seats {
		if s.ID != st.me && s.ID != controller && !s.Eliminated && s.Life > 0 {
			return false
		}
	}
	return true
}

// mayBlockThisTurn reports whether c can still be declared a blocker in
// this turn's combat: the bot's turn, before blocks, c untapped and not
// barred from blocking.
func (st *state) mayBlockThisTurn(c *protocol.CardView) bool {
	return st.myTurn && !c.Tapped && !hasRestriction(c, "cant_block") && !blocksDeclaredStep(st.step) && !combatOverStep(st.step)
}

// cantBlockRider reports a goad pick's wording that also bars its pick
// from blocking this turn.
func cantBlockRider(text string) bool {
	return strings.Contains(text, "can't block") || strings.Contains(text, "can’t block")
}
