package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_spent_rows_test.go is #8444's Config.RemovalDropsSpentRows, cut
// down from bot165's seed 165102 (turn 4, seat 1): Beast Within at a
// Rapacious Dragon whose enters trigger had already made its Treasures.

func noRemovalDropsSpent() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RemovalDropsSpentRows = false
	return heuristic.NewWithConfig(c)
}

// spentRowTable is the end step before the bot's turn (seat 2 active) with
// a Beast Within-like instant in hand, aimed at seat 1's power/power
// flyer, whose
// triggered rows are rows.
func spentRowTable(t *testing.T, power int, rows ...protocol.AbilityRowView) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	answer := spell(mine, 0, "Beast Within", "{2}{G}")
	answer.TypeLine = "Instant"
	answer.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	dragon := creature(cardID(1), 1, "Rapacious Dragon", power, power, func(c *protocol.CardView) {
		c.Abilities = []string{"flying"}
		c.AbilityRows = rows
	})
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(answer)), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))},
		withBattlefield(append([]protocol.CardView{dragon}, manaLands(3, 0, 100)...)...),
		withTurn(6, 2, "end"),
	)
	label := "Beast Within at the Rapacious Dragon"
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(dragon.InstanceID))), label
}

func TestRemovalIsNotPricedForASpentEntersTrigger(t *testing.T) {
	spent := protocol.AbilityRowView{Kind: "triggered", Label: "Create two Treasure tokens", Enters: true, Spent: true}
	engine := protocol.AbilityRowView{Kind: "triggered", Label: "Create a Treasure token"}
	const power = 1
	in, label := spentRowTable(t, power, spent)
	if got := chose(t, in, decide(t, noRemovalDropsSpent(), in)); got != label {
		t.Fatalf("with RemovalDropsSpentRows off the heuristic chose %q, want %q: the test shows nothing", got, label)
	}
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Pass priority" {
		t.Errorf("chose %q (%q), want the answer kept for a Dragon whose trigger is spent", chose(t, in, d), d.Reason)
	}
	// The same Dragon with a row that still fires is answered.
	in, label = spentRowTable(t, power, engine)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != label {
		t.Errorf("chose %q (%q), want %q: an unspent row is still what the removal takes", chose(t, in, d), d.Reason, label)
	}
	if heuristic.BaselineConfig().RemovalDropsSpentRows {
		t.Fatal("baseline must price every row as before")
	}
}
