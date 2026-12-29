package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// counter_wary_bait_test.go is #8142's Config.BaitPassesWaitTest
// (counter_wary_bait.go), after bot107's seed 10702003, turn 6: the bot
// holds a seven-mana key spell, and its commander, cheaper, is in the
// command zone. An azorius seat has three Islands open, six cards in
// hand and a counter seen. Before, the commander was cast as bait.

func counterBaitTable(t *testing.T) aiseat.Input {
	t.Helper()
	in := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}.input(t)
	wurm := creature(cardID(6), 0, "Pelakka Wurm", 7, 7, keywords("trample"))
	wurm.ManaCost = "{5}{G}{G}"
	in.View.Seats[0].Hand.Cards = append(in.View.Seats[0].Hand.Cards, wurm)
	in.View.Seats[0].Hand.Count = len(in.View.Seats[0].Hand.Cards)
	for i := range 2 {
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, planForest(cardID(40+i)))
	}
	in.View.Battlefield.Count = len(in.View.Battlefield.Cards)
	in.Moves = append(in.Moves, castMove(t, 0, wurm.InstanceID, "Cast Pelakka Wurm"))
	return in
}

func baitPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BaitPassesWaitTest = on
	c.CounterRiskSpent = false // the held chance is the risk here
	return heuristic.NewWithConfig(c)
}

func TestCommanderIsNoBaitTheWaitRuleWouldHold(t *testing.T) {
	in := counterBaitTable(t)
	d := decide(t, baitPolicy(false), in)
	got := chose(t, in, d)
	t.Logf("off: %q (%s)", got, d.Reason)
	if got != "Cast Lord Windgrace" {
		t.Fatalf("off: chose %q (%s), want the commander as bait: the test shows nothing", got, d.Reason)
	}
	d = decide(t, baitPolicy(true), in)
	got = chose(t, in, d)
	t.Logf("on: %q (%s)", got, d.Reason)
	if got == "Cast Lord Windgrace" {
		t.Errorf("on: chose %q (%s), want the commander held", got, d.Reason)
	}
	if heuristic.BaselineConfig().BaitPassesWaitTest {
		t.Fatal("BaselineConfig must leave BaitPassesWaitTest off")
	}
}

// With nothing open the commander is cast as before.
func TestCommanderBaitRuleNeedsTheRisk(t *testing.T) {
	in := counterBaitTable(t)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Island" {
			c.Tapped = true
		}
	}
	d := decide(t, baitPolicy(true), in)
	if got := chose(t, in, d); got == "Pass priority" {
		t.Errorf("Islands tapped: chose %q (%s), want a cast", got, d.Reason)
	}
}
