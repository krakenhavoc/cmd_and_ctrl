package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Tests for free_with_commander.go (#7974).

func freeManeuver() protocol.CardView {
	c := spell(cardID(20), 0, "Flawless Maneuver", "{2}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive"}, FreeWithCommander: true}
	return c
}

// commanderBody makes holdUpTable's creature a commander.
func commanderBody(in aiseat.Input) aiseat.Input {
	hand := in.View.Seats[0].Hand.Cards
	for i := range hand {
		hand[i].IsCommander = hand[i].Name == "Centaur"
	}
	return in
}

func TestNoManaHeldForWhatTheCommanderFrees(t *testing.T) {
	giants := []protocol.CardView{creature(cardID(1), 1, "Giant", 6, 6), creature(cardID(2), 1, "Giant", 6, 6)}
	in := commanderBody(holdUpTable(t, freeManeuver(), 10, giants...))
	wantOffNot(t, in, func(c *heuristic.Config) { c.CommanderFreesHolds = false }, "Cast Centaur")
	wantCast(t, in, "Cast Centaur")

	// A creature that is no commander frees nothing.
	wantCast(t, holdUpTable(t, freeManeuver(), 10, giants...), "Pass priority")

	// Teferi's Protection stops the lethal attack; the Maneuver does not
	// stand in for it.
	in = commanderBody(holdUpTable(t, freeManeuver(), 10, giants...))
	tp := shield(cardID(22))
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, tp)
	in.View.Seats[0].Hand.Count++
	in.Moves = append([]legal.Move(nil), append(in.Moves, castMove(t, 0, tp.InstanceID, "Cast Teferi's Protection"))...)
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Pass priority" || !strings.Contains(d.Reason, "mana for Teferi's Protection") {
		t.Errorf("the bot chose %q (%s), want a pass that holds up Teferi's Protection", moveLabel(in, d), d.Reason)
	}
}
