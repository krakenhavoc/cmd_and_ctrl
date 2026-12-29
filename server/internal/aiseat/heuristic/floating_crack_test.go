package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// floatingBaubleBoard is #10089's seed 11210101, T5 seq 867: the bot's
// own precombat main, its land drop made, Thran Dynamo tapped for the
// Bauble just cast, so {C}{C} floats with no untapped source left. The
// hand is Shark Typhoon, a Mountain and Pollywog Prodigy {1}{U}: none of
// it can spend colourless mana alone this turn.
func floatingBaubleBoard(t *testing.T, pool []protocol.ManaPoolRun, lands int) aiseat.Input {
	t.Helper()
	dynamo := rock(cardID(2), 0, "Thran Dynamo", "{4}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}{C}"})
	dynamo.Tapped = true
	bf := append(manaLands(lands, 0, 40), wayfarersBauble(cardID(1), 0), dynamo)
	for i := range 4 {
		l := land(cardID(60+i), 0)
		l.Tapped = true
		bf = append(bf, l)
	}
	typhoon := spellInHand(cardID(71), "Shark Typhoon", "Enchantment", "{5}{U}")
	typhoon.Controller, typhoon.Owner = seatID(0).String(), seatID(0).String()
	mountain := basicLand(cardID(72), "Mountain", "Mountain", "{R}")
	pollywog := creature(cardID(73), 0, "Pollywog Prodigy", 1, 3)
	pollywog.ManaCost = "{1}{U}"
	me := newSeat(0, withHand(typhoon, mountain, pollywog))
	me.LandDropsPerTurn, me.LandsPlayedThisTurn = 1, 1
	me.ManaPool = pool
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), baubleMove(t, 0, cardID(1)))
}

// #10089: the floating {C}{C} empties at the end of the step (CR 500.4)
// and nothing else can spend it, so the Bauble is cracked with it.
func TestBaubleIsCrackedWithFloatingManaNothingElseUses(t *testing.T) {
	in := floatingBaubleBoard(t, protocol.ManaPoolOf("C", "C"), 0)
	act, why, pass := baubleRank(heuristic.DefaultConfig(), in)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Wayfarer's Bauble: "+baubleLabel {
		t.Errorf("the heuristic chose %q (%s) (Bauble %.2f, %s; pass %.2f), want the Bauble cracked with the floating {C}{C}", got, d.Reason, act, why, pass)
	}
	cfg := heuristic.DefaultConfig()
	cfg.IdleManaNow = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != "Pass priority" {
		t.Errorf("with the switch off the heuristic chose %q, want a pass", got)
	}
}

// The Bauble still waits when the floating mana is not all that pays for
// it, when a static keeps it, or when another card can use it: an
// untapped Island makes Pollywog Prodigy castable with the {C}.
func TestBaubleWaitsWhenTheFloatingManaHasAUse(t *testing.T) {
	cases := map[string]aiseat.Input{
		"one floating":     floatingBaubleBoard(t, protocol.ManaPoolOf("C"), 1),
		"kept by a static": floatingBaubleBoard(t, []protocol.ManaPoolRun{{Color: "C", Count: 2, Keeps: true}}, 0),
	}
	island := floatingBaubleBoard(t, protocol.ManaPoolOf("C", "C"), 0)
	isl := basicLand(cardID(80), "Island", "Island", "{U}")
	isl.Controller, isl.Owner = seatID(0).String(), seatID(0).String()
	island.View.Battlefield.Cards = append(island.View.Battlefield.Cards, isl)
	cases["an Island for Pollywog"] = island
	for name, in := range cases {
		act, why, _ := baubleRank(heuristic.DefaultConfig(), in)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
			t.Errorf("%s: the heuristic chose %q (Bauble %.2f, %s), want a pass", name, got, act, why)
		}
	}
}
