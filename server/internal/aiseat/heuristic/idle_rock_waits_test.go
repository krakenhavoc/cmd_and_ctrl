package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_rock_waits_test.go — #6754: in the turn's last main phase a move
// that waits for the end step no longer vetoes an idle rock. A 13017
// round 9: Syr Konrad's {1}{B} mill (+0.20) kept Arcane Signet in hand
// with four mana open, and neither was used.

const millRow = "{1}{B}: Each player mills a card."

// konrad is seat 0's Syr Konrad with its instant-speed mill row.
func konrad(id string) protocol.CardView {
	c := creature(id, 0, "Syr Konrad, the Grim", 5, 4)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: millRow, ManaCost: "{1}{B}"}}
	return c
}

// rockAndMillBoard is idleRockBoard's main phase 2 with `lands` untapped
// Forests and Syr Konrad's mill on offer beside the Signet.
func rockAndMillBoard(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	bf := []protocol.CardView{konrad(cardID(20))}
	for i := 1; i <= lands; i++ {
		bf = append(bf, planForest(cardID(i)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(arcaneSignet(cardID(10), 0))), newSeat(1)},
		withTurn(9, 0, "postcombat_main"),
		withBattlefield(bf...),
	)
	return input(0, v, passMove(0), stampedCast(t, cardID(10), "Cast Arcane Signet", "{2}"),
		activateMove(t, 0, cardID(20), "Syr Konrad, the Grim: "+millRow, &legal.MoveCost{Mana: "{1}{B}"}))
}

func TestIdleRockIsCastPastAMoveThatWaitsForTheEndStep(t *testing.T) {
	in := rockAndMillBoard(t, 4)
	if v := rankValue(t, heuristic.New(), in, "Syr Konrad, the Grim: "+millRow); v <= heuristic.DefaultConfig().LeftoverThreshold {
		t.Fatalf("fixture: the mill is priced %+.2f; want it above the leftover bar, as in the logs", v)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.IdleRockPastWaits = false })
	if in.Moves[off.Index].Kind != "pass" {
		t.Fatalf("with the knob off the bot makes %q (%s); this board no longer shows the problem", moveLabel(in, off), off.Reason)
	}
	if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Arcane Signet" {
		t.Errorf("the bot makes %q (%s), want Arcane Signet: the mill waits for the end step and four mana pays for both", moveLabel(in, d), d.Reason)
	}
}

// With two Forests the Signet nets one mana of its two, which leaves one:
// not enough for the {1}{B} mill the end step may want.
func TestIdleRockKeepsTheMoveThatWaitsAffordable(t *testing.T) {
	in := rockAndMillBoard(t, 2)
	if d := decideWith(t, in, nil); moveLabel(in, d) == "Cast Arcane Signet" {
		t.Errorf("the bot casts the Signet (%s); want the mill's two mana kept", d.Reason)
	}
}
