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
	c.CounterRiskSpent = false // the held chance is the risk here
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

// With nine lands next turn pays for both. Off (#8650's
// CounterWaitBaitsPair) each waits a turn as before; on, the lesser goes
// now as the other's bait.
func TestKeySpellsNextTurnPaysForTheLesserGoesNow(t *testing.T) {
	in := counterQueueTable(t, 9)
	d := decide(t, pairPolicy(false), in)
	if got := chose(t, in, d); !matches(got, "") {
		t.Errorf("off: chose %q (%s), want both held: the test shows nothing", got, d.Reason)
	}
	d = decide(t, pairPolicy(true), in)
	if got := chose(t, in, d); got != "Cast Zegana, Utopian Speaker" {
		t.Errorf("on: chose %q (%s), want Zegana cast now as Mist Dancer's bait", got, d.Reason)
	}
}

func pairPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterWaitBaitsPair = on
	c.CounterRiskSpent = false // the held chance is the risk here
	return heuristic.NewWithConfig(c)
}

// pairTable is bot213's seed 213003, turn 11, in small (#8650): eleven
// lands, a six-mana key creature in hand and a six-mana commander in the
// command zone, a blue seat with three Islands open, six cards and a
// counter seen.
func pairTable(t *testing.T) aiseat.Input {
	t.Helper()
	titan := creature(cardID(5), 0, "Sun Titan", 6, 6, keywords("vigilance"))
	titan.ManaCost = "{4}{G}{G}"
	titan.Colors = []string{"G"}
	yshtola := creature(cardID(999), 0, "Y'shtola, Night's Blessed", 2, 4, commander())
	yshtola.ManaCost = "{4}{G}{G}"
	yshtola.Colors = []string{"G"}
	me := newSeat(0, withHand(titan))
	me.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{yshtola}}
	opp := newSeat(1, withHandCount(6))
	oppCmdr := creature(cardID(998), 1, "Opposing Commander", 3, 3, commander())
	oppCmdr.Colors = []string{"W", "U"}
	opp.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	var bf []protocol.CardView
	for i := range 11 {
		bf = append(bf, planForest(cardID(30+i)))
	}
	for i := range 3 {
		c := land(cardID(60+i), 1)
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}
		bf = append(bf, c)
	}
	v := newView([]protocol.PlayerView{me, opp, newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(11, 0, "precombat_main"),
		withLog(protocol.LogEvent{Seq: 10, Kind: protocol.LogCounter, Seat: 1}))
	return input(0, v, passMove(0), castMove(t, 0, titan.InstanceID, "Cast Sun Titan"),
		commandCastMove(t, 0, yshtola.InstanceID, "Cast Y'shtola, Night's Blessed"))
}

func TestPairedKeySpellsCastOneWithElevenLands(t *testing.T) {
	in := pairTable(t)
	d := decide(t, pairPolicy(false), in)
	got := chose(t, in, d)
	t.Logf("off: %q (%s)", got, d.Reason)
	if !matches(got, "") {
		t.Fatalf("off: chose %q (%s), want both held: the test shows nothing", got, d.Reason)
	}
	d = decide(t, pairPolicy(true), in)
	got = chose(t, in, d)
	t.Logf("on: %q (%s)", got, d.Reason)
	if matches(got, "") {
		t.Errorf("on: passed (%s) with eleven lands and two six-drops that next turn pays for", d.Reason)
	}
	if heuristic.BaselineConfig().CounterWaitBaitsPair {
		t.Fatal("BaselineConfig must leave CounterWaitBaitsPair off")
	}
	if !heuristic.DefaultConfig().CounterWaitBaitsPair {
		t.Fatal("DefaultConfig must have CounterWaitBaitsPair on")
	}
}
