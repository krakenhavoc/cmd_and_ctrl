package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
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
	cfg.FloatingManaIsFree = false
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

// skydiverFloatBoard is #10089's seed 11210108, T4 seq 551: an Island and
// Thran Dynamo are the bot's untapped sources, and an opponent controls a
// Thopter token, Amulet of Vigor and Simic Signet. Kicked for X=1
// ({2}{U}) the Skydiver taps both and floats a {C}; X=2 ({3}{U}) taps the
// same two with nothing left over. The enumerator offers X=2 first.
func skydiverFloatBoard(t *testing.T, dynamo bool) aiseat.Input {
	t.Helper()
	id := cardID(stealXThief)
	thief := creature(id, 0, "Thieving Skydiver", 2, 1)
	thief.ManaCost = "{1}{U}"
	thief.Purpose = &protocol.PurposeView{Kicked: &protocol.PurposeView{EntersSteals: "artifact", EntersStealsUpToX: true}}
	thopter := oppGolem(30, "", 1)
	thopter.Name, thopter.TypeLine, thopter.Abilities = "Thopter", "Token Artifact Creature — Thopter", []string{"flying"}
	isl := basicLand(cardID(50), "Island", "Island", "{U}")
	bf := []protocol.CardView{thopter, oppArtifact(31, "{1}"), oppArtifact(32, "{2}"), isl}
	if dynamo {
		bf = append(bf, rock(cardID(51), 0, "Thran Dynamo", "{4}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}{C}{C}"}))
	} else {
		for i := range 3 {
			bf = append(bf, basicLand(cardID(52+i), "Wastes", "Wastes", "{C}"))
		}
	}
	me := newSeat(0, withHand(thief))
	me.LandDropsPerTurn, me.LandsPlayedThisTurn = 1, 1
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	lo, hi := 1, 2
	moves := []legal.Move{passMove(0)}
	for _, x := range []int{2, 1} {
		m := stampedCast(t, id, fmt.Sprintf("X=%d", x), fmt.Sprintf("{%d}{U}", x+1))
		m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "optional_costs": []int{0}, "x_value": x})
		m.Value = &legal.MoveValue{Kind: legal.ValueX, Min: &lo, Max: &hi}
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

// #10089: X=2 spends the {C} X=1 would float and lose, so it costs no
// more and the bot kicks for X=2. With four one-mana lands X=2 taps one
// more land, and the cheaper X is still taken.
func TestSkydiverKickedForTheXItsSourcesPayAnyway(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.FloatingManaIsFree = false
	in := skydiverFloatBoard(t, true)
	if got, _ := stealXPick(t, on, in); got != "X=2" {
		t.Errorf("the bot chose %s (X=2 %.3f, X=1 %.3f), want X=2: X=1 floats a {C}", got,
			rankValue(t, heuristic.NewWithConfig(on), in, "X=2"), rankValue(t, heuristic.NewWithConfig(on), in, "X=1"))
	}
	if got, _ := stealXPick(t, off, in); got != "X=1" {
		t.Errorf("with the switch off the bot chose %s, want X=1", got)
	}
	lands := skydiverFloatBoard(t, false)
	if got, _ := stealXPick(t, on, lands); got != "X=1" {
		t.Errorf("with one-mana lands the bot chose %s, want X=1", got)
	}
}
