package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// passing_control.go is Config.PricePassingControl (#6924): a permanent
// whose control passes to the next player each upkeep is priced as the
// opponent's threat it becomes, even while the bot holds it.
//
// Alexios, Deimos of Kosmos ("at the beginning of each player's upkeep,
// that player gains control of Alexios") was priced by whoever held it
// at the moment. In #3615's round 13 lost games the bot held it, read it
// as its own creature, and passed on Beast Within at it (E 13001 sw
// round 10); the next upkeep it came back as an opponent's 8/8 trampler
// and killed the bot. The card now declares ControlPassesEachUpkeep.
//
// With the switch on, a removal pick of such a permanent the bot
// controls is priced as a pick of an opponent's: cardTargetValue and
// damageCardValue give it the removal price, a harmful pick of it is not
// charged as the loss of the bot's own permanent (pricedTargetsHarm,
// castRemovesOwn, ownRemovalReturnValue), and what the removal gives its
// controller (Beast Within's 3/3) is the bot's gain. Everything else
// (attacks, blocks, the board's strength) still reads it as the bot's
// creature while it holds it, as it is.

// #7840 (Config.PassingControlSparesOwner): not when the bot owns it.
// Alexios, the one card that declares ControlPassesEachUpkeep, can't
// attack its owner, so one of the bot's own goes round the table as an
// attacker at the opponents and comes back at the bot's upkeep. In the
// data69 round (seed 9969407, turn 5) group-hug cast its own Alexios and
// then Path to Exile at it (+6.45, over Path at Y'shtola), read as the
// opponent's 4/4 trampler it would become. The view sends no "can't
// attack its owner" row while the owner holds it (a row naming the
// controller says nothing), so the owner is read here.

// passesAway reports whether c is a permanent of the bot's whose
// control passes on at the next upkeep, priced as an opponent's.
func (st *state) passesAway(c *protocol.CardView) bool {
	if st.passingSparesOwner && c != nil && c.Owner == st.me {
		return false
	}
	return st.passingControl && c != nil && c.Controller == st.me && !c.Unimplemented &&
		c.Purpose != nil && c.Purpose.ControlPassesEachUpkeep
}

// ownPasser reports whether c is a permanent the bot owns whose control
// passes each upkeep, held by an opponent now (#7840): an Alexios of the
// bot's own that came back to it at its upkeep and goes round again,
// never attacking it. Removal at it is priced as at the bot's own. In
// data69's seed 9969407, turn 6, the Alexios the bot had just cast
// passed to an opponent, and Path to Exile went at it (+10.62).
func (st *state) ownPasser(c *protocol.CardView) bool {
	return st.passingSparesOwner && c != nil && c.Owner == st.me && c.Controller != st.me && !c.Unimplemented &&
		c.Purpose != nil && c.Purpose.ControlPassesEachUpkeep
}

// countsAsMine reports whether a removal pick of c is priced as the
// loss of the bot's own permanent: one it controls that stays (not
// passesAway), or one of its own an opponent holds for a turn
// (ownPasser).
func (st *state) countsAsMine(c *protocol.CardView) bool {
	return c != nil && ((c.Controller == st.me && !st.passesAway(c)) || st.ownPasser(c))
}

// sweepLoser is the seat a sweep's removal of permanent c is charged to:
// its controller, or, for a permanent of the bot's that passes away at
// the next upkeep (Config.SweepPassingControl), the opponent who takes
// it then. In #3615's round 13 lost games the bot held Alexios and Lord
// Windgrace's +2 discarded Kindred Dominance as a dead wipe (E 13026 ns),
// the one card that killed it; Alexios then hit the bot for 8, 9 and 8.
func (st *state) sweepLoser(cfg Config, c *protocol.CardView) string {
	if cfg.SweepPassingControl && st.passesAway(c) {
		if id := st.nextOpponent(); id != "" {
			return id
		}
	}
	return c.Controller
}

// nextOpponent is the first opponent after the bot in seat order still
// in the game: the player whose upkeep comes next.
func (st *state) nextOpponent() string {
	if st.view == nil {
		return ""
	}
	seats := st.view.Seats
	at := -1
	for i := range seats {
		if seats[i].ID == st.me {
			at = i
		}
	}
	if at < 0 {
		return ""
	}
	for k := 1; k < len(seats); k++ {
		s := &seats[(at+k)%len(seats)]
		if !s.Eliminated {
			return s.ID
		}
	}
	return ""
}
