package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_extra_combat_test.go is Config.PriceExtraCombatCasts for a
// permanent's enters row (#8300): All-Out Assault's "When this enchantment
// enters, if it's your main phase, there is an additional combat phase
// after this phase followed by an additional main phase. When you next
// attack this turn, untap each creature you control."

// allOutAssaultTable is the bot's main phase in step: three untapped 4/4s, five
// lands, an opponent on oppLife with no creatures, and in hand All-Out
// Assault (its enters row declaring a vigilant added combat unless bare)
// and a vanilla 5/5 for the same five mana. The moves are pass, the
// enchantment and the 5/5.
func allOutAssaultTable(t *testing.T, step string, oppLife int, bare bool) (protocol.GameView, []legal.Move) {
	t.Helper()
	bf := manaLandsAnyColour(5)
	for i := 0; i < 3; i++ {
		bf = append(bf, creature(cardID(10+i), 0, "Bear", 4, 4))
	}
	row := protocol.AbilityRowView{Kind: "triggered", Label: "All-Out Assault — an additional combat phase and main phase", Enters: true}
	if !bare {
		row.Purpose = &protocol.PurposeView{ExtraCombat: 1, ExtraCombatAttackers: "vigilant"}
	}
	ench := enchantment(cardID(1), 0, "All-Out Assault", "{2}{R}{W}{B}", func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, row)
	})
	body := creature(cardID(2), 0, "Craw Wurm", 5, 5)
	body.ManaCost = "{3}{R}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(ench, body)), newSeat(1, withLife(oppLife))},
		withBattlefield(bf...), withTurn(6, 0, step))
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast All-Out Assault"), castMove(t, 0, cardID(2), "Cast Craw Wurm")}
}

// Before combat the three 4/4s attack in the added combat, untap as they
// attack, and attack again in the turn's own: 24 at a seat on 24. The
// enchantment goes over the 5/5; priced as its body alone it did not.
func TestEntersExtraCombatIsCastForTheKillBeforeCombat(t *testing.T) {
	v, moves := allOutAssaultTable(t, "precombat_main", 24, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the second swing kills, so All-Out Assault goes", i, why)
	}
	if i, _ := decideOn(t, noExtraCombatCasts(), v, moves...); i == 1 {
		t.Errorf("with the switch off All-Out Assault was cast too; the test no longer shows the difference")
	}
	bv, bm := allOutAssaultTable(t, "precombat_main", 24, true)
	if i, _ := decideOn(t, heuristic.New(), bv, bm...); i == 1 {
		t.Errorf("an enters row that declares no combat was priced for one")
	}
}

// After combat, with the team home, the added combat is 12 at a seat on
// 12.
func TestEntersExtraCombatAfterCombat(t *testing.T) {
	v, moves := allOutAssaultTable(t, "postcombat_main", 12, false)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("decided %d (%s); the added combat kills, so All-Out Assault goes", i, why)
	}
}
