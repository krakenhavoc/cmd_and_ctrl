package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_star_test.go — #9686: at a Star table (ADR 0252) the bot
// resolves first the ping that takes out its last enemy, and last the one
// that takes out an ally whose leaving completes another seat's pair.
// Seat 0's enemies are seats 2 and 3 (seat 2 out); seat 4's are 1 and 2.

func starHellriderOrderInput(t *testing.T, takesOut ...string) aiseat.Input {
	t.Helper()
	ping := func(n int) pendingTrig {
		return pendingTrig{label: "Hellrider — 1 damage to the defending player",
			text:   "Whenever a creature you control attacks, Hellrider deals 1 damage to the player or planeswalker it's attacking.",
			source: creature(cardID(60+n), 0, "Hellrider", 3, 3)}
	}
	in := triggerOrderInput(t, 20, ping(0), ping(1))
	v := &in.View
	v.Seats = append(v.Seats, newSeat(4))
	for i := range v.Seats {
		v.Seats[i].StarEnemies = []string{seatID((i + 2) % 5).String(), seatID((i + 3) % 5).String()}
	}
	v.Seats[2].Eliminated = true
	v.Seats[1].Life, v.Seats[3].Life = 1, 1
	opts := v.PendingChoices[0].TriggerOptions
	for i := range opts {
		opts[i].TakesOut = []string{takesOut[i]}
	}
	return in
}

func TestTriggerOrderAtAStarTableResolvesTheWinningPingFirst(t *testing.T) {
	ally, enemy := seatID(1).String(), seatID(3).String()
	// Declared: the ally's ping (0) then the enemy's (1).
	in := starHellriderOrderInput(t, ally, enemy)
	if got := orderChosen(t, nil, in); got != "1,0" {
		t.Errorf("resolved %s, want the last enemy's ping (1) before the ally's (0), which hands seat 4 the game", got)
	}
	if got := orderChosen(t, func(c *heuristic.Config) { c.StarTriggerOrder = false }, in); got != "0,1" {
		t.Errorf("StarTriggerOrder off resolved %s, want the declared order", got)
	}
	in = starHellriderOrderInput(t, enemy, ally)
	if got := orderChosen(t, nil, in); got != "0,1" {
		t.Errorf("resolved %s, want the last enemy's ping (0) first", got)
	}
}

// The suggestion a player (and a "never" seat) gets is the same order.
func TestStarDepartureTraitsReadTheSeatsPairs(t *testing.T) {
	in := starHellriderOrderInput(t, seatID(1).String(), seatID(3).String())
	var win, hand protocol.TriggerTraits
	protocol.StarDepartureTraits(&in.View, seatID(0).String(), []string{seatID(3).String()}, &win)
	protocol.StarDepartureTraits(&in.View, seatID(0).String(), []string{seatID(1).String()}, &hand)
	if !win.StarWins || win.StarHandsWin {
		t.Errorf("the last enemy's departure: %+v, want a win only", win)
	}
	if hand.StarWins || !hand.StarHandsWin {
		t.Errorf("the ally's departure: %+v, want it to hand the win to seat 4", hand)
	}
	// Nobody out: no single departure completes a pair.
	in.View.Seats[2].Eliminated = false
	var none protocol.TriggerTraits
	protocol.StarDepartureTraits(&in.View, seatID(0).String(), []string{seatID(3).String(), seatID(1).String()}, &none)
	if none.StarWins || none.StarHandsWin {
		t.Errorf("with nobody out: %+v, want neither", none)
	}
}
