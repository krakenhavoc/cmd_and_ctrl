package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_rock_test.go is #8681's Config.CounterHoldCastsRock
// (counter_wary_rock.go), after bot216's seed 21600105, round 8: the bot
// holds its key spell for a later turn against a blue seat's open mana,
// with a two-mana rock in hand and the mana to cast it. Before, the
// postcombat main passed with the rock in hand and the mana unused.

func counterRockTable(t *testing.T, step string) aiseat.Input {
	t.Helper()
	key := creature(cardID(5), 0, "Butcher of Malakir", 5, 4, keywords("flying"))
	key.ManaCost = "{2}{G}{G}"
	key.Colors = []string{"G"}
	signet := rock(cardID(6), 0, "Mind Stone", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"})
	me := newSeat(0, withHand(key, signet))
	opp := newSeat(1, withHandCount(6))
	oppCmdr := creature(cardID(998), 1, "Opposing Commander", 3, 3, commander())
	oppCmdr.Colors = []string{"W", "U"}
	opp.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, planForest(cardID(30+i)))
	}
	for i := range 3 {
		c := land(cardID(60+i), 1)
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}
		bf = append(bf, c)
	}
	v := newView([]protocol.PlayerView{me, opp, newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(8, 0, step),
		withLog(protocol.LogEvent{Seq: 10, Kind: protocol.LogCounter, Seat: 1}))
	mv := []legal.Move{passMove(0),
		castMove(t, 0, key.InstanceID, "Cast Butcher of Malakir"),
		castMove(t, 0, signet.InstanceID, "Cast Mind Stone")}
	return input(0, v, mv...)
}

func rockPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CounterHoldCastsRock = on
	c.CounterRiskSpent = false // the held chance is the risk here
	return heuristic.NewWithConfig(c)
}

func TestCounterHoldCastsTheIdleRockFirst(t *testing.T) {
	in := counterRockTable(t, "postcombat_main")
	d := decide(t, rockPolicy(false), in)
	got := chose(t, in, d)
	t.Logf("off: %q (%s)", got, d.Reason)
	if !matches(got, "") || !strings.Contains(d.Reason, "for a later turn") {
		t.Fatalf("off: chose %q (%s), want Butcher held for a later turn: the test shows nothing", got, d.Reason)
	}
	d = decide(t, rockPolicy(true), in)
	got = chose(t, in, d)
	t.Logf("on: %q (%s)", got, d.Reason)
	if got != "Cast Mind Stone" {
		t.Errorf("on: chose %q (%s), want Mind Stone cast before the hold's pass", got, d.Reason)
	}
	if heuristic.BaselineConfig().CounterHoldCastsRock {
		t.Fatal("BaselineConfig must leave CounterHoldCastsRock off")
	}
}

// Before combat the postcombat main may still want the mana: the hold
// passes as before.
func TestCounterHoldKeepsTheRockBeforeCombat(t *testing.T) {
	in := counterRockTable(t, "precombat_main")
	d := decide(t, rockPolicy(true), in)
	if got := chose(t, in, d); got == "Cast Mind Stone" {
		t.Errorf("chose %q (%s), want no rock before combat", got, d.Reason)
	}
}
