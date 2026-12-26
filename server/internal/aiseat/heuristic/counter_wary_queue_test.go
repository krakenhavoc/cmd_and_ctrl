package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_queue_test.go is #8459's Config.CounterWaitCountsQueue
// (counter_wary_queue.go), after data108's seed 10810302, round 6: the bot
// has five lands open and two key creatures in hand, a four-drop and a
// five-drop. A blue seat has three Islands open, six cards and a counter
// seen. Before, both waited "for a later turn" and the mana went unused.

func counterQueueTable(t *testing.T, forests int) aiseat.Input {
	t.Helper()
	zegana := creature(cardID(5), 0, "Zegana, Utopian Speaker", 4, 4)
	zegana.ManaCost = "{2}{G}{G}"
	zegana.Colors = []string{"G"}
	dancer := creature(cardID(6), 0, "Mist Dancer", 5, 5, keywords("flying"))
	dancer.ManaCost = "{4}{G}"
	dancer.Colors = []string{"G"}
	me := newSeat(0, withHand(zegana, dancer))
	opp := newSeat(1, withHandCount(6))
	oppCmdr := creature(cardID(998), 1, "Opposing Commander", 3, 3, commander())
	oppCmdr.Colors = []string{"W", "U"}
	opp.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	var bf []protocol.CardView
	for i := range forests {
		bf = append(bf, planForest(cardID(30+i)))
	}
	for i := range 3 {
		c := land(cardID(60+i), 1)
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}
		bf = append(bf, c)
	}
	v := newView([]protocol.PlayerView{me, opp, newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(6, 0, "postcombat_main"),
		withLog(protocol.LogEvent{Seq: 10, Kind: protocol.LogCounter, Seat: 1}))
	mv := []legal.Move{passMove(0), castMove(t, 0, zegana.InstanceID, "Cast Zegana, Utopian Speaker")}
	if forests >= 5 {
		mv = append(mv, castMove(t, 0, dancer.InstanceID, "Cast Mist Dancer"))
	}
	return input(0, v, mv...)
}

func queuePolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterWaitCountsQueue = on
	return heuristic.NewWithConfig(c)
}

func TestTwoWaitingKeySpellsCastTheLesserNow(t *testing.T) {
	in := counterQueueTable(t, 5)
	d := decide(t, queuePolicy(false), in)
	got := chose(t, in, d)
	t.Logf("off: %q (%s)", got, d.Reason)
	if !matches(got, "") || !strings.Contains(d.Reason, "for a later turn") {
		t.Fatalf("off: chose %q (%s), want both held for a later turn: the test shows nothing", got, d.Reason)
	}
	d = decide(t, queuePolicy(true), in)
	got = chose(t, in, d)
	t.Logf("on: %q (%s)", got, d.Reason)
	if got != "Cast Zegana, Utopian Speaker" {
		t.Errorf("on: chose %q (%s), want Zegana cast now as Mist Dancer's bait", got, d.Reason)
	}
	if heuristic.BaselineConfig().CounterWaitCountsQueue {
		t.Fatal("BaselineConfig must leave CounterWaitCountsQueue off")
	}
}

// With one key spell payable the wait is as before: nothing queues.
func TestOneWaitingKeySpellStillWaits(t *testing.T) {
	in := counterQueueTable(t, 4)
	d := decide(t, queuePolicy(true), in)
	if got := chose(t, in, d); !matches(got, "") {
		t.Errorf("on: chose %q (%s), want Zegana held", got, d.Reason)
	}
}

// With nine lands next turn pays for both: each waits a turn as before.
func TestKeySpellsNextTurnPaysForWaitAsBefore(t *testing.T) {
	in := counterQueueTable(t, 9)
	d := decide(t, queuePolicy(true), in)
	if got := chose(t, in, d); !matches(got, "") {
		t.Errorf("on: chose %q (%s), want both held", got, d.Reason)
	}
}
