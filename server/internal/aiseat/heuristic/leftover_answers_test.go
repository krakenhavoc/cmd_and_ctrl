package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leftover_answers_test.go is #6696's Config.LeftoverKeepsAnswers.

// leftoverBoltTable is judged-5b100a3a-218-s3's shape: the end step
// before the bot's turn, one untapped Mountain and Lightning Bolt in hand,
// and target the only opposing creature.
func leftoverBoltTable(t *testing.T, target protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myBolt(mine))), newSeat(1, withHandCount(7)), newSeat(2, withHandCount(7))},
		withBattlefield(append([]protocol.CardView{target}, manaLands(1, 0, 100)...)...),
		withTurn(6, 2, "end"),
	)
	v.Turn.PriorityHolder = 0
	label := "Bolt the " + target.Name
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(target.InstanceID))), label
}

func TestLeftoverManaDoesNotSpendARemovalCard(t *testing.T) {
	feeder := creature(cardID(1), 1, "Carrion Feeder", 1, 1)
	in, label := leftoverBoltTable(t, feeder)
	off := heuristic.DefaultConfig()
	off.LeftoverKeepsAnswers = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("with the switch off chose %q (%q), want %q: the test shows nothing", got, d.Reason, label)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Bolt kept", got, d.Reason)
	}
	if heuristic.BaselineConfig().LeftoverKeepsAnswers {
		t.Fatal("baseline must let leftover mana spend removal as before")
	}
}

// A pick worth the cast on its own price is still made: the rule only
// takes away the leftover bar.
func TestLeftoverKeepStillKillsAThreat(t *testing.T) {
	mage := creature(cardID(1), 1, "Archmage", 3, 3, func(c *protocol.CardView) {
		c.Abilities = []string{"flying", "lifelink"}
	})
	in, label := leftoverBoltTable(t, mage)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
	}
}
