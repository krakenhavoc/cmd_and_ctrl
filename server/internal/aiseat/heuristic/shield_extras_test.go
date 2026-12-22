package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_extras_test.go is #7169's Config.ShieldsWithExtras
// (shield_save.go).
//
// survive1's seed 154501, round 12: mkc-blame-game (seat 0 here) on 16
// life, the last two seats left. Thrummingbird (11/11) and Atraxa (12/10),
// both flying, attack it: 23 damage, and it has nothing to block a flier
// with. It held Take the Bait with four lands untapped through begin
// combat, declare attackers and declare blockers, and died.

// takeTheBait is Take the Bait as the catalog declares it.
func takeTheBait(id string) protocol.CardView {
	c := spell(id, 0, "Take the Bait", "{2}{R}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "combat_grant"}, ShieldsController: true}
	return c
}

func baitTable(t *testing.T, life, power int, step string, purpose *protocol.PurposeView) aiseat.Input {
	t.Helper()
	bird := creature(cardID(1), 1, "Thrummingbird", power, 11, keywords("flying"), attacking(0))
	atraxa := creature(cardID(2), 1, "Atraxa, Praetors' Voice", 12, 10, keywords("flying"), attacking(0))
	ant := creature(cardID(3), 0, "Agitator Ant", 4, 4)
	bait := takeTheBait(cardID(20))
	if purpose != nil {
		bait.Purpose = purpose
	}
	bf := append([]protocol.CardView{bird, atraxa, ant}, manaLands(4, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(bait)), newSeat(1, withLife(36))},
		withBattlefield(bf...), withTurn(12, 1, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Take the Bait"))
}

func TestFullShieldIsCastAgainstALethalAttack(t *testing.T) {
	// combatDamageSave reads the declare blockers step, as for Fog.
	in := baitTable(t, 16, 11, "declare_blockers", nil)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Take the Bait" {
		t.Errorf("at 16 life: chose %q (%q), want Take the Bait", chose(t, in, d), d.Reason)
	}
	// Off, the arena's `heuristic-pureshields`: the combat_grant keeps it
	// off the shield price, and the bot dies holding it.
	off := withConfig(func(c *heuristic.Config) { c.ShieldsWithExtras = false })
	in = baitTable(t, 16, 11, "declare_blockers", nil)
	if got := chose(t, in, decide(t, off, in)); got != "Pass priority" {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
	// Not lethal, and small: 13 at 40 life is worth less than the card.
	safe := baitTable(t, 40, 1, "declare_blockers", nil)
	if got := chose(t, safe, decide(t, heuristic.New(), safe)); got != "Pass priority" {
		t.Errorf("at 40 life chose %q, want to keep it", got)
	}
	// A spell that prevents something without shielding its controller
	// (no ShieldsController) is not read as a fog.
	partial := &protocol.PurposeView{Answers: &[]string{"prevent", "combat_grant"}}
	in = baitTable(t, 16, 11, "declare_blockers", partial)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("without ShieldsController chose %q, want the flat price's pass", got)
	}
}
