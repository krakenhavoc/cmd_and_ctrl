package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_sweep_body_test.go pins Config.HeldSweepChargesBody (#8078) on the
// bot88 window (seed 8800200, round 4): four lands, Supreme Verdict and
// Kynaios and Tiro in hand, five small creatures on the opponents' boards.
// The bot cast Kynaios, and the Verdict killed him the next turn.

func heldSweepInput(t *testing.T, lands int, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	verdict := wrathOfGod(cardID(40), 0)
	verdict.Name, verdict.ManaCost = "Supreme Verdict", "{1}{W}{W}{U}"
	kynaios := creature(cardID(41), 0, "Kynaios", 2, 8, commander(), withCost("{R}{G}{W}{U}"))
	mana := manaLands(lands, 0, 100)
	for i := range mana {
		mana[i].ManaAbilities[0].Produced = "{W|U|B|R|G}"
	}
	bf := append(mana, foes...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(verdict, kynaios)),
		newSeat(1, withHandCount(6)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5))},
		withBattlefield(bf...), withTurn(4, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, verdict.InstanceID, "Supreme Verdict"), castMove(t, 0, kynaios.InstanceID, "Kynaios"))
}

func heldSweepPick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.HeldSweepChargesBody = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func smallBoards() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(10), 1, "Icetill Explorer", 2, 4), creature(cardID(11), 1, "Tireless Provisioner", 3, 2),
		creature(cardID(12), 3, "Cloud of Faeries", 1, 1), creature(cardID(13), 3, "Yuriko", 1, 3),
		creature(cardID(14), 3, "Satoru Umezawa", 2, 4),
	}
}

func TestABodyIsNotCastIntoItsOwnCastableWipe(t *testing.T) {
	in := heldSweepInput(t, 4, smallBoards()...)
	if got := heldSweepPick(t, true, in); got != "Supreme Verdict" {
		t.Errorf("cast %q, want the wipe before the commander it would kill", got)
	}
	if got := heldSweepPick(t, false, in); got != "Kynaios" {
		t.Errorf("switch off: cast %q; the test no longer shows the difference", got)
	}
}

func TestAHeldWipeChargesABodyOnlyWhenItMatters(t *testing.T) {
	// Eight lands pay both: the plan orders the body after the wipe.
	in := heldSweepInput(t, 8, smallBoards()...)
	if on, off := heldSweepPick(t, true, in), heldSweepPick(t, false, in); on != off {
		t.Errorf("mana for both: the switch changed the cast from %q to %q", off, on)
	}
	// Nothing worth wiping: the body is cast either way.
	in = heldSweepInput(t, 4, creature(cardID(10), 1, "Bear", 2, 2))
	if on, off := heldSweepPick(t, true, in), heldSweepPick(t, false, in); on != off || on != "Kynaios" {
		t.Errorf("one Bear: cast %q on and %q off, want Kynaios both ways", on, off)
	}
	// Three lands: the wipe is not payable now, so nothing is charged.
	in = heldSweepInput(t, 3, smallBoards()...)
	if on, off := heldSweepPick(t, true, in), heldSweepPick(t, false, in); on != off {
		t.Errorf("wipe not payable: the switch changed the cast from %q to %q", off, on)
	}
}
