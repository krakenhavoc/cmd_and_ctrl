package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// gift_removal_hold_test.go is bot52's Resculpt window: seed 52014,
// turn 2, m3c-tricky-terrain (Omo) with Island and Forest open, Arcane
// Signet in hand and Resculpt ("Exile target artifact or creature. Its
// controller creates a 4/4 blue and red Elemental creature token.").
// The bot held Resculpt for an opponent's Dire Fleet Daredevil (2/1)
// over its turn-2 rock, then exiled the 2/1 into a 4/4. The catalog
// declared Resculpt without the 4/4 it hands over, as Rapid
// Hybridization, Pongify and Beast Within declare their 3/3.

func resculptCard(id string, declared bool) protocol.CardView {
	c := spell(id, 0, "Resculpt", "{1}{U}")
	c.TypeLine = "Instant"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	if declared {
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{
			Slot: 0, Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 4, TokenToughness: 4},
		}}
	}
	return c
}

func resculptTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	daredevil := creature(cardID(1), 1, "Dire Fleet Daredevil", 2, 1)
	resculpt := resculptCard(cardID(20), declared)
	signet := rockCard(cardID(21), "Arcane Signet", "{2}", "{W|U|B|R|G}")
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(resculpt, signet, bigSpell(cardID(40)), bigSpell(cardID(41))), landPlayed(1)),
			newSeat(1, withHandCount(6)), newSeat(2, withHandCount(6)), newSeat(3, withHandCount(6))},
		withBattlefield(daredevil, basicOf(cardID(100), "Island", "{U}"), basicOf(cardID(101), "Forest", "{G}")),
		withTurn(2, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		castMove(t, 0, signet.InstanceID, "Cast Arcane Signet"),
		castMove(t, 0, resculpt.InstanceID, "Cast Resculpt targeting Dire Fleet Daredevil", cardTarget(daredevil.InstanceID)))
}

// Undeclared, Resculpt is a plain exile and the hold wins: the test
// shows the difference. Declared, the 4/4 outweighs the 2/1, there is
// nothing to hold for, and the rock is cast.
func TestResculptsFourFourIsNoReasonToHoldOverTheTurnTwoRock(t *testing.T) {
	old := resculptTable(t, false)
	if got := chose(t, old, decide(t, heuristic.New(), old)); got == "Cast Arcane Signet" {
		t.Fatalf("undeclared Resculpt: chose %q; the test no longer shows the difference", got)
	}
	in := resculptTable(t, true)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Arcane Signet" {
		t.Errorf("declared Resculpt: chose %q (%s); want the Signet", got, d.Reason)
	}
}
