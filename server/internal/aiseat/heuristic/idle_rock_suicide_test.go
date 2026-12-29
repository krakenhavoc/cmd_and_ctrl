package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_rock_suicide_test.go is data166's idle rock that loses the game
// (idle_rock_suicide.go).

// idleElvesBoard is the second main phase of turn 9: seven Forests,
// Guardian Project on the battlefield, Llanowar Elves in hand and `library`
// cards in the library. The Elves' entry draws a card.
func idleElvesBoard(t *testing.T, library int) aiseat.Input {
	t.Helper()
	bf := []protocol.CardView{enterEngine(cardID(20), 0, "Guardian Project", protocol.PurposeView{Draws: 1})}
	for i := 1; i <= 7; i++ {
		bf = append(bf, planForest(cardID(i)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(llanowarElves(cardID(10), 0)), withLibraryCount(library)), newSeat(1)},
		withTurn(9, 0, "postcombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v, passMove(0), stampedCast(t, cardID(10), "Cast Llanowar Elves", "{G}"))
}

// TestIdleRockIsNotCastWhenItsEntryDecksTheBot: with an empty library the
// Elves' Guardian Project draw loses the game (CR 704.5b), so the idle
// mana source is not cast; with a library it still is.
func TestIdleRockIsNotCastWhenItsEntryDecksTheBot(t *testing.T) {
	in := idleElvesBoard(t, 30)
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Llanowar Elves" {
		t.Fatalf("with 30 cards in library the bot makes %q (%s), want the Elves; this board no longer shows the idle rock", moveLabel(in, d), d.Reason)
	}
	in = idleElvesBoard(t, 0)
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Pass priority" {
		t.Errorf("with an empty library the bot makes %q (%s), want a pass", moveLabel(in, d), d.Reason)
	}
	// Without IdleLateRocks there is no idle cast to refuse.
	if d := decideWith(t, in, func(c *heuristic.Config) { c.IdleLateRocks = false }); moveLabel(in, d) != "Pass priority" {
		t.Errorf("with IdleLateRocks off the bot makes %q (%s), want a pass", moveLabel(in, d), d.Reason)
	}
}
