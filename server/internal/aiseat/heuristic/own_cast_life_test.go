package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_cast_life_test.go — #7061: a cast pays the life the bot's own Teval
// charges for it.

func freeOwnCastLife() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ChargeOwnCastLife = false })
}

// A rock the cleanup would discard is left to it when the bot's own Teval
// charges two life for the cast (judged-11908ba4-1450-s3).
func TestRockIsNotReleasedUnderTeval(t *testing.T) {
	in := vesselTable(t, 10)
	teval := creature(cardID(2), 0, "Teval, Arbiter of Virtue", 6, 6)
	teval.Tapped = true
	teval.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Lose life equal to that spell's mana value"}}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, teval)
	in.View.Seats[0].Life = 8
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Thought Vessel" {
		t.Error("the Vessel was cast for two life the bot need not pay")
	}
	if got := chose(t, in, decide(t, freeOwnCastLife(), in)); got != "Cast Thought Vessel" {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	in.View.Seats[0].Life = 40
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Thought Vessel" {
		t.Errorf("at 40 life chose %q; two life is a fair price for a rock", got)
	}
	// And the spell that would take its last life is never cast.
	in.View.Seats[0].Life = 2
	if got := valueOfMove(t, heuristic.New(), in, 1); got > -5 {
		t.Errorf("a cast for the bot's last life scored %.2f", got)
	}
}
