package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ready_sweep_cast_test.go is #9894's Config.CastReadsReadySweep
// (ready_sweep_cast.go): a creature's cast reads an opponent's wipe that is
// ready on the battlefield.

// bigSweeperWalker is seat 1's Elspeth-like planeswalker at loyalty, whose
// −3 destroys every creature with power 4 or greater.
func bigSweeperWalker(loyalty int) protocol.CardView {
	cost := -3
	return protocol.CardView{
		InstanceID: cardID(50), Name: "Champion Walker",
		Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Legendary Planeswalker — Test", ManaCost: "{4}{W}{W}", KnownByYou: true,
		Counters: map[string]int{"loyalty": loyalty},
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "−3: Destroy all creatures with power 4 or greater.", LoyaltyCost: &cost, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures_power_4_or_greater", How: "destroy"}}},
		},
	}
}

// readySweepCastTable is the bot's first main phase with three Mountains, a
// Giant 6/6 on its side, and Wurm (5/5) and Bear (2/2), both {2}{R}, in
// hand. Seat 1 has the walker beside two 1/1s and five lands.
func readySweepCastTable(t *testing.T, walker protocol.CardView) aiseat.Input {
	t.Helper()
	wurm := creature(cardID(21), 0, "Wurm", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
	bear := creature(cardID(22), 0, "Bear", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{2}{R}" })
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Giant", 6, 6),
		walker,
		creature(cardID(2), 1, "Squire", 1, 1),
		creature(cardID(3), 1, "Page", 1, 1),
	}
	bf = append(append(bf, manaLands(3, 0, 100)...), manaLands(5, 1, 200)...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(wurm, bear), withLife(30)),
			newSeat(1, withLife(30), withHandCount(3)),
			newSeat(2, withLife(30), withHandCount(3)),
			newSeat(3, withLife(30), withHandCount(3)),
		},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, wurm.InstanceID, "Cast Wurm"),
		castMove(t, 0, bear.InstanceID, "Cast Bear"))
}

func readySweepCastPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CastReadsReadySweep = on
	return heuristic.NewWithConfig(c)
}

// The 5/5 waits while the walker can −3 on its next turn, and the 2/2,
// which the −3 spares, is cast; at 2 loyalty the −3 is out of reach and the
// 5/5 is cast.
func TestCastWaitsOutAWipeOnTheBattlefield(t *testing.T) {
	for _, tc := range []struct {
		name    string
		loyalty int
		on, off string
	}{
		{"the walker can −3 next turn", 5, "Cast Bear", "Cast Wurm"},
		{"the walker is at 2: no −3 next turn", 2, "Cast Wurm", "Cast Wurm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := readySweepCastTable(t, bigSweeperWalker(tc.loyalty))
			d := decide(t, readySweepCastPolicy(true), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, tc.on)
			} else {
				t.Logf("on: %q (%s)", got, d.Reason)
			}
			off := decide(t, readySweepCastPolicy(false), in)
			if got := chose(t, in, off); got != tc.off {
				t.Errorf("off: chose %q (%s), want %q", got, off.Reason, tc.off)
			}
		})
	}
}

// A wipe that would cost its controller more than it takes is no threat:
// with the controller's own 7/7 on the battlefield and the bot's Giant
// gone, the −3 suits nobody and the 5/5 is cast.
func TestCastIgnoresAWipeThatDoesNotSuitItsController(t *testing.T) {
	in := readySweepCastTable(t, bigSweeperWalker(5))
	cards := in.View.Battlefield.Cards[:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Name != "Giant" {
			cards = append(cards, c)
		}
	}
	cards = append(cards, creature(cardID(4), 1, "Colossus", 7, 7))
	in.View.Battlefield.Cards, in.View.Battlefield.Count = cards, len(cards)
	d := decide(t, readySweepCastPolicy(true), in)
	if got := chose(t, in, d); got != "Cast Wurm" || strings.Contains(d.Reason, "wipe ready") {
		t.Errorf("chose %q (%s), want the Wurm with no charge", got, d.Reason)
	}
}

func TestReadySweepCastOffInBaseline(t *testing.T) {
	if heuristic.BaselineConfig().CastReadsReadySweep || !heuristic.DefaultConfig().CastReadsReadySweep {
		t.Error("CastReadsReadySweep: want on in DefaultConfig and off in BaselineConfig")
	}
}
