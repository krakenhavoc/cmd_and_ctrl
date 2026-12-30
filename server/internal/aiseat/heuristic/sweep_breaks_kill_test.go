package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_breaks_kill_test.go pins Config.SweepKeepsDeclaredKill (#9876) on
// data145's window (seed 14510602, round 11): seat 0's declared swing
// kills a seat on 12 life with no creatures, and Kozilek's Return in the
// declare-attackers step would also kill its own attacking Eternal
// Witness, leaving the seat on 1.

// returnSweep is an instant dealing 2 damage to each creature.
func returnSweep(id string, controller int) protocol.CardView {
	c := spell(id, controller, "Kozilek's Return", "{2}{R}")
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 2}}
	return c
}

// declaredKillInput is seat 0 in its own declare-attackers step with the
// attackers attacking seat 1 (12 life) and Kozilek's Return in hand, and
// small creatures on seats 2 and 3 that the sweep kills.
func declaredKillInput(t *testing.T, step string, attackers []protocol.CardView, defenders ...protocol.CardView) aiseat.Input {
	t.Helper()
	kr := returnSweep(cardID(40), 0)
	for i := range attackers {
		attackers[i].Tapped = true
		attackers[i].AttackingTarget = seatID(1).String()
	}
	small := []protocol.CardView{
		creature(cardID(30), 2, "Topography Tracker", 2, 2),
		creature(cardID(31), 3, "Kaust", 2, 2, commander()),
		creature(cardID(32), 2, "Vampire", 1, 1),
		creature(cardID(33), 2, "Vampire", 1, 1),
		creature(cardID(34), 3, "Nelly Borca", 2, 4),
		creature(cardID(35), 2, "Temple Altisaur", 3, 4),
		creature(cardID(36), 3, "Elf", 2, 2),
		creature(cardID(37), 2, "Goblin", 2, 1),
		creature(cardID(38), 3, "Spirit", 1, 1),
	}
	bf := append(append(append(manaLands(3, 0, 100), attackers...), defenders...), small...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(35), withHand(kr)),
		newSeat(1, withLife(12), withHandCount(3)), newSeat(2, withLife(32), withHandCount(4)), newSeat(3, withLife(35), withHandCount(4))},
		withBattlefield(bf...), withTurn(11, 0, step))
	return input(0, v, passMove(0), castMove(t, 0, kr.InstanceID, "Cast Kozilek's Return"))
}

func declaredKillPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SweepKeepsDeclaredKill = on
	// The defending seat has no creature, so the sweep clears no
	// blocker: #10320's SweepOwnCombatNeedsBlocker would hold it either
	// way. Off, the sweep is weighed in the combat as #9876 measured it.
	cfg.SweepOwnCombatNeedsBlocker = false
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func data145Attackers() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(10), 0, "Ulalek", 2, 5, commander()),
		creature(cardID(11), 0, "Eternal Witness", 2, 1),
		creature(cardID(12), 0, "Oblivion Sower", 5, 8),
		creature(cardID(13), 0, "Cayth", 4, 4),
	}
}

func TestASweepInOwnCombatKeepsTheDeclaredKill(t *testing.T) {
	in := declaredKillInput(t, "declare_attackers", data145Attackers())
	if got := declaredKillPick(t, true, in); got != "Pass priority" {
		t.Errorf("13 into an empty board at 12 life: chose %q, want to pass and keep the Witness", got)
	}
	if got := declaredKillPick(t, false, in); got != "Cast Kozilek's Return" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

func TestASweepThatLeavesTheKillIsPricedAsBefore(t *testing.T) {
	// The Witness is a 2/4: the sweep kills none of the attackers.
	att := data145Attackers()
	att[1] = creature(cardID(11), 0, "Witness", 2, 4)
	in := declaredKillInput(t, "declare_attackers", att)
	if on, off := declaredKillPick(t, true, in), declaredKillPick(t, false, in); on != off {
		t.Errorf("no attacker dies: the switch changed the pick from %q to %q", off, on)
	}
	// Short of lethal anyway (16 life): nothing to keep.
	in = declaredKillInput(t, "declare_attackers", data145Attackers())
	in.View.Seats[1].Life = 16
	if on, off := declaredKillPick(t, true, in), declaredKillPick(t, false, in); on != off {
		t.Errorf("no kill declared: the switch changed the pick from %q to %q", off, on)
	}
	// The defender's 1/1 blocker stops the kill as it stands; the sweep
	// kills it and the Witness both, and 11 of 12 is no worse than before.
	in = declaredKillInput(t, "declare_attackers", data145Attackers(), creature(cardID(20), 1, "Thopter", 1, 1))
	if on, off := declaredKillPick(t, true, in), declaredKillPick(t, false, in); on != off {
		t.Errorf("a blocker already stops the kill: the switch changed the pick from %q to %q", off, on)
	}
}

func TestASweepAfterBlocksKeepsTheDeclaredKill(t *testing.T) {
	in := declaredKillInput(t, "declare_blockers", data145Attackers())
	if got := declaredKillPick(t, true, in); got != "Pass priority" {
		t.Errorf("no blocks, 13 at 12 life: chose %q, want to pass", got)
	}
}
