package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// taxed_swing_hold_test.go pins #7210's Config.HoldTaxedSwingMana
// (taxed_swing_hold.go): the owner's decision of 2026-12-23, a taxed
// attack that does not kill, against the last opponent only.

func taxedSwingPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.HoldTaxedSwingMana = on
	return heuristic.NewWithConfig(cfg)
}

// taxedSwingView is the bot on 30 with n attackers of size p/p, forests
// Forests and the {4} engine, and one opponent on 40 behind Propaganda
// ({2} a creature) with no blockers.
func taxedSwingView(forests, n, p int, hand ...protocol.CardView) protocol.GameView {
	bf := finisherForests(forests, 40)
	for i := range n {
		bf = append(bf, creature(cardID(10+i), 0, "Beast", p, p))
	}
	bf = append(bf, otcEngine(cardID(1)), propaganda(cardID(30), 1))
	return newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(hand...)), newSeat(1, withLife(40))},
		withBattlefield(bf...), withTurn(15, 0, "precombat_main"))
}

func engineMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0), activateMove(t, 0, cardID(1), "{4}, {T}: Draw a card.", &legal.MoveCost{Mana: "{4}"})}
}

// 211001 rounds 14 and 15 at a readable size: four 6/6s do not kill a
// seat on 40, but the two attackers the {4} activation costs are worth
// more than its card, which twelve Forests pay for beside the whole
// attack.
func TestHeadsUpATaxedAttackKeepsItsMana(t *testing.T) {
	moves := engineMoves(t)
	i, why := decideOn(t, taxedSwingPolicy(true), taxedSwingView(8, 4, 6), moves...)
	if i != 0 || !strings.Contains(why, "attack first: 4 attackers") {
		t.Errorf("switch on: chose %d (%s); want the pass to combat, the mana kept for the tax", i, why)
	}
	if i, why := decideOn(t, taxedSwingPolicy(false), taxedSwingView(8, 4, 6), moves...); i != 1 {
		t.Errorf("switch off: chose %d (%s); the test no longer shows the difference", i, why)
	}
	if i, why := decideOn(t, taxedSwingPolicy(true), taxedSwingView(12, 4, 6), moves...); i != 1 {
		t.Errorf("twelve Forests: chose %d (%s); {8} is left for the tax, so the activation is made", i, why)
	}
}

// The attack has to be worth more than the spend: four 1/1s do not hold
// the activation.
func TestATaxedAttackWorthLessThanTheSpendHoldsNothing(t *testing.T) {
	if i, why := decideOn(t, taxedSwingPolicy(true), taxedSwingView(8, 4, 1), engineMoves(t)...); i != 1 {
		t.Errorf("chose %d (%s); want the activation, worth more than four points of damage", i, why)
	}
}

// The owner's line: with a second opponent alive nothing is held for a
// swing that does not kill.
func TestATaxedAttackHoldsNothingWithTwoOpponents(t *testing.T) {
	v := taxedSwingView(8, 4, 6)
	v.Seats = append(v.Seats, newSeat(2, withLife(40)))
	if i, why := decideOn(t, taxedSwingPolicy(true), v, engineMoves(t)...); i != 1 {
		t.Errorf("chose %d (%s); want the activation, two opponents are left", i, why)
	}
	v.Seats[2].Eliminated = true
	if i, why := decideOn(t, taxedSwingPolicy(true), v, engineMoves(t)...); i != 0 {
		t.Errorf("third seat eliminated: chose %d (%s); want the pass to combat", i, why)
	}
}

// Spending that makes the attack better, takes the tax away or gives its
// mana back goes first; a plain body of the same cost waits.
func TestASpendThatHelpsTheTaxedAttackIsNotHeld(t *testing.T) {
	plain := creature(cardID(2), 0, "Plain", 2, 2)
	plain.ManaCost = "{3}{G}"
	hasty := creature(cardID(2), 0, "Hasty", 14, 6, keywords("haste"))
	hasty.ManaCost = "{3}{G}"
	anthem := enchantment(cardID(2), 0, "Anthem", "{3}{G}", func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Creatures you control get +3/+3."}}
	})
	drake := creature(cardID(2), 0, "Drake", 2, 3)
	drake.ManaCost = "{3}{G}"
	drake.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Untap up to five lands"}}
	removal := spell(cardID(2), 0, "Naturalize", "{3}{G}")
	for _, tc := range []struct {
		name string
		card protocol.CardView
		move legal.Move
		want int
	}{
		{"a plain body", plain, castMove(t, 0, cardID(2), "Cast Plain"), 0},
		{"a hasty 14/6", hasty, castMove(t, 0, cardID(2), "Cast Hasty"), 1},
		{"an anthem", anthem, castMove(t, 0, cardID(2), "Cast Anthem"), 1},
		{"a body that untaps its lands", drake, castMove(t, 0, cardID(2), "Cast Drake"), 1},
		{"removal for the tax", removal, castMove(t, 0, cardID(2), "Cast Naturalize", map[string]string{"kind": "permanent", "id": cardID(30)}), 1},
	} {
		v := taxedSwingView(8, 4, 6, tc.card)
		if i, why := decideOn(t, taxedSwingPolicy(true), v, passMove(0), tc.move); i != tc.want {
			t.Errorf("%s: chose %d (%s), want %d", tc.name, i, why, tc.want)
		}
		if i, why := decideOn(t, taxedSwingPolicy(false), v, passMove(0), tc.move); i != 1 {
			t.Errorf("%s, switch off: chose %d (%s), want the cast", tc.name, i, why)
		}
	}
}
