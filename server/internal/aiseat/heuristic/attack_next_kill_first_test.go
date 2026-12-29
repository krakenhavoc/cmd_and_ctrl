package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_next_kill_first_test.go pins #9813 (Config.NextKillFirst): the
// bonus for setting up next turn's kill (#6609) is not paid when another
// opponent, taking its turn before the bot's next, can already finish the
// seat once the attack lands.

// nextKillTakenBoard is nextKillBoard with a 6/6 flyer for seat 2: once
// a Goblin puts seat 1 on 6, seat 2's turn comes first, and the Dragon
// flies over Tatyova for the 6.
func nextKillTakenBoard() protocol.GameView {
	v := nextKillBoard()
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(904), 2, "Dragon", 6, 6, keywords("flying")))
	return v
}

func TestNoNextKillBonusWhenAnotherSeatFinishesFirst(t *testing.T) {
	v := nextKillTakenBoard()
	in := input(0, v, nextKillMoves(t)...)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "next turn's kill") {
		t.Fatalf("decided %q (%s); seat 2's Dragon kills seat 1 before my turn, so there is no kill of mine to set up", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.NextKillFirst = false })
	if !strings.Contains(off.Reason, "next turn's kill") {
		t.Fatalf("knob off: decided %q (%s); want #6609's bonus as before", chose(t, in, off), off.Reason)
	}
}

// A flyer that falls one short leaves the kill the bot's: the bonus
// stands.
func TestNextKillBonusWhenTheOtherSeatFallsShort(t *testing.T) {
	v := nextKillBoard()
	v.Battlefield.Cards = append(v.Battlefield.Cards, creature(cardID(904), 2, "Drake", 5, 5, keywords("flying")))
	in := input(0, v, nextKillMoves(t)...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") || !strings.Contains(d.Reason, "next turn's kill") {
		t.Fatalf("decided %q (%s); seat 2's 5 power leaves seat 1 on 1, the kill is still mine to set up", got, d.Reason)
	}
}

// TestRaceGoesAtTheSeatItConnectsWith's board with a 10/10 Wurm: seat 2,
// on 10 with no creature, dies to it on seat 1's turn whatever the race
// deals it now, so the race goes at seat 1 instead.
func TestNoNewRaceAtASeatAnotherFinishesFirst(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(1), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(2), 0, "Drake", 3, 3, keywords("flying")),
		creature(cardID(3), 0, "Bear", 2, 2),
		creature(cardID(900), 1, "Wall of Wings", 2, 4, keywords("flying")),
		creature(cardID(901), 1, "Wurm", 10, 10, tapped()),
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(8), withHandCount(7)), newSeat(2, withLife(10))},
		withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(1), 1), attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(2), 1), attackMove(t, 0, cardID(2), 2),
		attackMove(t, 0, cardID(3), 1), attackMove(t, 0, cardID(3), 2))
	base := func(c *heuristic.Config) { c.AttackOpenSeats, c.AttackTowardKill = false, false }
	d := decideWith(t, in, base)
	if got := chose(t, in, d); strings.Contains(got, "Seat2") {
		t.Fatalf("decided %q (%s); seat 1's Wurm finishes seat 2 before the race's second turn", got, d.Reason)
	}
	// The original 5/5 Wurm needs the race's 8 to finish seat 2: that
	// race is the bot's to run.
	v.Battlefield.Cards[4].Power, v.Battlefield.Cards[4].Toughness = 5, 5
	if got := chose(t, in, decideWith(t, in, base)); !strings.Contains(got, "Seat2") {
		t.Fatalf("5/5 Wurm: decided %q; the race at seat 2 stands when it is the bot's damage that brings it in reach", got)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { base(c); c.NextKillFirst = false })
	if got := chose(t, in, off); !strings.Contains(got, "Seat2") || !strings.Contains(off.Reason, "race") {
		t.Fatalf("knob off: decided %q (%s); want the race at seat 2, as before", got, off.Reason)
	}
}
