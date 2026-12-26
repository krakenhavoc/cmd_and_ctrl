package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activated_sweep_stops_kill_test.go pins Config.ActivatedSweepStopsNextKill
// (#8368): #8077's SweepStopsNextKill bonus for an activated wipe, as a cast
// one gets it. Seat 0 at life holds an artifact whose "{T}, Sacrifice: Destroy
// all creatures." is its only way to stop the next opponent's flier, which
// its three ground 4/4s can't block, and a 2/4 commander it can cast instead.
// The wipe takes the 4/4s too, so priced by the board alone it loses.

// groundBodies is seat 0's three 4/4s without flying or reach.
func groundBodies() []protocol.CardView {
	return []protocol.CardView{creature(cardID(20), 0, "Bear A", 4, 4), creature(cardID(21), 0, "Bear B", 4, 4), creature(cardID(22), 0, "Bear C", 4, 4)}
}

const stoneWipe = "{T}, Sacrifice this artifact: Destroy all creatures."

func activatedStopsInput(t *testing.T, life int, mine []protocol.CardView, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	sweep := protocol.SweepView{Matches: "creatures", How: "destroy"}
	stone := protocol.CardView{
		InstanceID: cardID(30), Name: "Wiping Stone",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: stoneWipe, SorcerySpeed: true,
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	cmdr := creature(cardID(41), 0, "Aminatou", 2, 4, commander(), withCost("{1}{W}{U}{B}"))
	bf := append(append(append(manaLands(4, 0, 100), stone), mine...), foes...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(cmdr)),
		newSeat(1, withHandCount(4)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(4))},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), activate(t, 0, stone.InstanceID, "Wiping Stone: "+stoneWipe, nil),
		castMove(t, 0, cmdr.InstanceID, "Aminatou"))
}

func activatedStopsPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.ActivatedSweepStopsNextKill = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return in.Moves[d.Index].Label
}

func TestAnActivatedWipeAtLowLifeStopsTheNextLethalAttack(t *testing.T) {
	drake := creature(cardID(10), 1, "Drake", 3, 3, keywords("flying"))
	in := activatedStopsInput(t, 1, groundBodies(), drake)
	if got := activatedStopsPick(t, true, in); got != "Wiping Stone: "+stoneWipe {
		t.Errorf("at 1 life before a 3/3 flier: chose %q, want the wipe", got)
	}
	if got := activatedStopsPick(t, false, in); got == "Wiping Stone: "+stoneWipe {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

func TestAnActivatedWipeStopsKillOnlyWhenItMatters(t *testing.T) {
	drake := creature(cardID(10), 1, "Drake", 3, 3, keywords("flying"))
	// Away from low life nothing changes.
	in := activatedStopsInput(t, 30, groundBodies(), drake)
	if on, off := activatedStopsPick(t, true, in), activatedStopsPick(t, false, in); on != off {
		t.Errorf("at 30 life the switch changed the pick from %q to %q", off, on)
	}
	// An indestructible attacker survives the wipe: the attack still kills.
	god := creature(cardID(10), 1, "God", 3, 3, keywords("flying", "indestructible"))
	in = activatedStopsInput(t, 1, groundBodies(), god)
	if on, off := activatedStopsPick(t, true, in), activatedStopsPick(t, false, in); on != off {
		t.Errorf("an indestructible attacker: the switch changed the pick from %q to %q", off, on)
	}
	// A blocker with reach already holds the flier off: nothing to stop.
	spider := creature(cardID(23), 0, "Spider", 2, 5, keywords("reach"))
	in = activatedStopsInput(t, 1, append(groundBodies(), spider), drake)
	if on, off := activatedStopsPick(t, true, in), activatedStopsPick(t, false, in); on != off {
		t.Errorf("a reach blocker holds the only attacker: the switch changed the pick from %q to %q", off, on)
	}
}

// TestAFateCounterSparesItsPermanentFromTheWipe pins Config.SweepSparesCounter
// (#8368): Oblivion Stone's wipe declares the counter it spares. With the
// bot's three 4/4s holding fate counters, the wipe at 30 life takes only the
// opponent's flier. Read, that is a one-sided wipe; unread, the Partial share
// charges half of each 4/4 and the commander is cast instead.
func TestAFateCounterSparesItsPermanentFromTheWipe(t *testing.T) {
	const oWipe = "{5}, {T}, Sacrifice this artifact: Destroy each nonland permanent without a fate counter on it, then remove all fate counters from all permanents."
	mine := groundBodies()
	for i := range mine {
		mine[i].Counters = map[string]int{"fate": 1}
	}
	drake := creature(cardID(10), 1, "Drake", 3, 3, keywords("flying"))
	dragon := creature(cardID(11), 2, "Dragon", 6, 6, keywords("flying"))
	in := activatedStopsInput(t, 30, mine, drake, dragon)
	stone := &in.View.Battlefield.Cards[4]
	if stone.Name != "Wiping Stone" {
		t.Fatalf("card 4 is %q", stone.Name)
	}
	stone.Name = "Oblivion Stone"
	stone.Counters = map[string]int{"fate": 1}
	stone.ActivatedAbilities[0].Label = oWipe
	stone.ActivatedAbilities[0].Purpose.Sweep = &protocol.SweepView{Matches: "nonland_permanents", How: "destroy", Partial: true, SparesCounter: "fate"}
	in.Moves[1].Label = "Oblivion Stone: " + oWipe
	pick := func(on bool) string {
		cfg := heuristic.DefaultConfig()
		cfg.SweepSparesCounter = on
		d := decide(t, heuristic.NewWithConfig(cfg), in)
		t.Logf("on=%v: %s", on, d.Reason)
		return in.Moves[d.Index].Label
	}
	if got := pick(true); got != "Oblivion Stone: "+oWipe {
		t.Errorf("fate counters on the bot's board: chose %q, want the wipe", got)
	}
	if got := pick(false); got == "Oblivion Stone: "+oWipe {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}
