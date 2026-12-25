package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_stops_kill_test.go pins Config.SweepStopsNextKill (#8077) on the
// bot88 window (seed 8800306, round 9): at low life, the bot holds a wipe
// it can cast while the next opponent's creature kills it, and casts its
// commander instead.

// stopsKillInput is seat 0's main phase at life, with Wrath of God and a
// 2/4 commander in hand, four lands, and the foes on the opponents' boards.
func stopsKillInput(t *testing.T, life int, mine []protocol.CardView, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	wrath := wrathOfGod(cardID(40), 0)
	cmdr := creature(cardID(41), 0, "Aminatou", 2, 4, commander(), withCost("{1}{W}{U}{B}"))
	bf := append(append(manaLands(4, 0, 100), mine...), foes...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(wrath, cmdr)),
		newSeat(1, withHandCount(4)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(4))},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, wrath.InstanceID, "Wrath of God"), castMove(t, 0, cmdr.InstanceID, "Aminatou"))
}

func stopsKillPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SweepStopsNextKill = on
	// #8130's reserve share also casts a wipe in front of a lethal board;
	// off here, so these tests show SweepStopsNextKill alone.
	cfg.WipeReserveUnderPressure = false
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func TestAWipeAtLowLifeStopsTheNextLethalAttack(t *testing.T) {
	demon := creature(cardID(10), 1, "Demon", 7, 5)
	altisaur := creature(cardID(11), 2, "Altisaur", 2, 5)
	in := stopsKillInput(t, 1, nil, demon, altisaur)
	if got := stopsKillPick(t, true, in); got != "Wrath of God" {
		t.Errorf("at 1 life before a 7/5: cast %q, want the wipe", got)
	}
	if got := stopsKillPick(t, false, in); got != "Aminatou" {
		t.Errorf("switch off: cast %q; the test no longer shows the difference", got)
	}
}

func TestAWipeStopsKillOnlyWhenItMatters(t *testing.T) {
	demon := creature(cardID(10), 1, "Demon", 7, 5)
	altisaur := creature(cardID(11), 2, "Altisaur", 2, 5)
	// Away from low life nothing changes.
	in := stopsKillInput(t, 30, nil, demon, altisaur)
	if on, off := stopsKillPick(t, true, in), stopsKillPick(t, false, in); on != off {
		t.Errorf("at 30 life the switch changed the cast from %q to %q", off, on)
	}
	// An indestructible attacker survives Wrath of God: the attack still kills.
	god := creature(cardID(10), 1, "God", 7, 5, keywords("indestructible"))
	in = stopsKillInput(t, 1, nil, god, altisaur)
	if on, off := stopsKillPick(t, true, in), stopsKillPick(t, false, in); on != off {
		t.Errorf("an indestructible attacker: the switch changed the cast from %q to %q", off, on)
	}
	// A blocker of the bot's already holds the attack off: nothing to stop.
	wall := creature(cardID(20), 0, "Wall", 0, 8)
	in = stopsKillInput(t, 5, []protocol.CardView{wall}, creature(cardID(10), 1, "Bear", 3, 3))
	if on, off := stopsKillPick(t, true, in), stopsKillPick(t, false, in); on != off {
		t.Errorf("a wall blocks the only attacker: the switch changed the cast from %q to %q", off, on)
	}
}
