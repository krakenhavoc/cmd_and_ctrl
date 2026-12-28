package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_bait_wait_test.go is #9592: bot272's seed 2720104, where
// Living Death waited three turns behind baits, in small. #7978's table
// with a bait in hand and one Forest fewer: six lands pay for Lord
// Windgrace or for Grizzly Bears, not for both, so each turn's bait spends
// the commander's mana.

func baitWaitPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterBaitCountsWait = on
	c.CounterRiskSpent = false // the held chance is the risk here (#9957)
	return heuristic.NewWithConfig(c)
}

func baitWaitInput(t *testing.T, turn int) aiseat.Input {
	t.Helper()
	tab := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, bait: true}
	in := tab.input(t)
	var bf []protocol.CardView
	for _, c := range in.View.Battlefield.Cards {
		if c.InstanceID != cardID(30) {
			bf = append(bf, c)
		}
	}
	in.View.Battlefield.Cards = bf
	in.View.Battlefield.Count = len(bf)
	in.View.Turn.Seq = 4 + 4*turn
	in.View.Turn.Number = 4 + 4*turn
	return in
}

func TestBaitTurnsCountTowardTheWaitCap(t *testing.T) {
	for _, tc := range []struct {
		on   bool
		want []string
	}{
		{true, []string{"Cast Grizzly Bears", "Cast Grizzly Bears", "Cast Lord Windgrace"}},
		{false, []string{"Cast Grizzly Bears", "Cast Grizzly Bears", "Cast Grizzly Bears"}},
	} {
		p := baitWaitPolicy(tc.on)
		for turn, want := range tc.want {
			in := baitWaitInput(t, turn)
			d := decide(t, p, in)
			got := chose(t, in, d)
			t.Logf("on=%v turn %d: %q (%s)", tc.on, turn+1, got, d.Reason)
			if !matches(got, want) {
				t.Errorf("on=%v turn %d: chose %q (%s), want %q", tc.on, turn+1, got, d.Reason, orPass(want))
			}
		}
	}
	if heuristic.BaselineConfig().CounterBaitCountsWait {
		t.Fatal("BaselineConfig must leave CounterBaitCountsWait off")
	}
	if !heuristic.DefaultConfig().CounterBaitCountsWait {
		t.Fatal("DefaultConfig must have CounterBaitCountsWait on")
	}
}
