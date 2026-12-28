package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_before_combat_test.go pins judged115's
// Config.ShieldCommanderBeforeCombat (shield_commander.go).

// germWindow is seed 11500101, turn 8, at a readable size: Lightning Greaves
// on Aurelia, the Law Above (flying, vigilance and haste of her own) and
// the Phyrexian Germ under Kaldra Compleat, `power` power with first strike,
// trample, indestructible and haste, before combat. `on` wears the Greaves
// and the equip offered moves them to `to`. sickGerm makes the Germ a
// creature with no haste that entered this turn.
func germWindow(t *testing.T, step, on, to string, power int, sickGerm bool) aiseat.Input {
	t.Helper()
	worn := func(id string, kws ...string) cardOpt {
		if id == on {
			kws = append(kws, "shroud")
		}
		return keywords(kws...)
	}
	cmdr := creature(cardID(1), 0, "Aurelia, the Law Above", 5, 5, worn(cardID(1), "flying", "vigilance", "haste"))
	cmdr.IsCommander = true
	germKws := []string{"first strike", "trample", "indestructible", "haste"}
	germOpts := []cardOpt{}
	if sickGerm {
		germKws = []string{"first strike", "trample", "indestructible"}
		germOpts = append(germOpts, sick())
	}
	germ := creature(cardID(2), 0, "Phyrexian Germ", power, power, append(germOpts, worn(cardID(2), germKws...))...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cmdr, germ, staticGreaves(cardID(3), 0, attachedToCard(on)), land(cardID(10), 0)),
		withTurn(9, 0, step))
	return input(0, v, passMove(0), equipMove(t, 0, cardID(3), to))
}

func TestGreavesStayOnTheCommanderBeforeCombat(t *testing.T) {
	cmdr, germ := cardID(1), cardID(2)
	off := withConfig(func(c *heuristic.Config) { c.ShieldCommanderBeforeCombat = false })
	in := germWindow(t, "precombat_main", cmdr, germ, 5, false)
	if got := decide(t, heuristic.New(), in); got.Index != 0 {
		t.Errorf("chose %d (%s); the Germ has haste, so the Greaves stay on Aurelia", got.Index, got.Reason)
	}
	if got := decide(t, off, in); got.Index != 1 {
		t.Errorf("switch off: chose %d (%s); the test shows nothing", got.Index, got.Reason)
	}
	// Whatever the Germ's size, at most one direction pays before combat,
	// and the direction is the one after combat's: no equip a turn each way.
	for power := 1; power <= 12; power++ {
		there := decide(t, heuristic.New(), germWindow(t, "precombat_main", cmdr, germ, power, false)).Index
		back := decide(t, heuristic.New(), germWindow(t, "precombat_main", germ, cmdr, power, false)).Index
		if there == 1 && back == 1 {
			t.Errorf("a %d/%d Germ: the Greaves move both ways before combat", power, power)
		}
		after := decide(t, heuristic.New(), germWindow(t, "postcombat_main", germ, cmdr, power, false)).Index
		if there == 1 && after == 1 {
			t.Errorf("a %d/%d Germ: the Greaves go to the Germ before combat and back after it", power, power)
		}
	}
}

// A creature that needs the haste is the haste rule's (haste_equip_move.go),
// not this one's: the switch changes nothing there.
func TestGreavesBeforeCombatLeaveAHasteMoveAlone(t *testing.T) {
	cmdr, germ := cardID(1), cardID(2)
	for power := 1; power <= 12; power++ {
		// A fresh policy each time: a haste move is made once a turn.
		off := withConfig(func(c *heuristic.Config) { c.ShieldCommanderBeforeCombat = false })
		in := germWindow(t, "precombat_main", cmdr, germ, power, true)
		if on, was := decide(t, heuristic.New(), in).Index, decide(t, off, in).Index; on != was {
			t.Errorf("a sick %d/%d Germ: chose %d on, %d off", power, power, on, was)
		}
	}
}
