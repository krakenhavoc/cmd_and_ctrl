package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_this_or_nontoken_9923_test.go — #9923, from the
// trig132 audit: Angelic Sell-Sword's and Radagast the Brown's "this or
// another nontoken creature you control enters" declared no entry filter,
// so every token batch beside them asked "Angelic Sell-Sword watches
// permanents entering the battlefield". The Sell-Sword in play sees no
// token entering.

const t132AngelicSellSwordOracle = "60c77b18-c111-4e16-ad19-2ef32582cd9e"

func TestAngelicSellSwordDoesNotAskBesideATokenBatch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Angelic Sell-Sword", "Creature — Angel Mercenary", t132AngelicSellSwordOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Young Pyromancer", "Creature — Human Shaman", youngPyromancerOracle8, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
	oppLife := opp.Life
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Young Pyromancer and Guttersnipe beside Angelic Sell-Sword asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Elemental")); n != 1 {
		t.Errorf("%d Elementals, want 1", n)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Mercenary")); n != 0 {
		t.Errorf("%d Mercenaries, want none: the Elemental is a token", n)
	}
	if opp.Life != oppLife-2 {
		t.Errorf("opponent's life %d → %d, want -2", oppLife, opp.Life)
	}
}
