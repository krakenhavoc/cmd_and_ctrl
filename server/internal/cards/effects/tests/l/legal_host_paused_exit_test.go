package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rest in Peace and Dauthi Voidwalker both replace an opponent's Aura going
// to the graveyard, so the order is asked (CR 616.1), once, although the
// Aura is still on the battlefield while the question is open.
func TestAnIllegalAuraWithTwoReplacementsAsksOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, opp.ID)
	aura := attchkAura(g, opp.ID, "Pacifism", attchkPacifism, "W")
	attchkAttach(t, g, aura, bear)
	rip := attchkPush(g, me.ID, game.Card{Name: "Rest in Peace", TypeLine: "Enchantment", OracleID: "087f9ad7-e74f-40e2-8102-1ed2925d0418"})
	walker := attchkPush(g, me.ID, game.Card{Name: "Dauthi Voidwalker", TypeLine: "Creature — Dauthi Rogue", OracleID: "f1c2dbe2-fbe0-4058-bdf1-91d1b1832786", Power: 3, Toughness: 2})
	attchkSettle(t, g)

	attchkEquip(t, g, me.ID, "Sword of Light and Shadow", attchkLightAndShadow, bear)
	g.RunStateChecksForTest()
	g.RunStateChecksForTest()
	if n := len(g.PendingChoices); n != 1 {
		t.Fatalf("%d questions for one Aura, want 1", n)
	}
	effectstest.AnswerOrderBySource(t, g, rip, walker)
	if n := len(g.PendingChoices); n != 0 {
		t.Errorf("%d questions left after the answer", n)
	}
	if !g.Exile.Contains(aura) {
		t.Error("the Aura was not exiled")
	}
}
