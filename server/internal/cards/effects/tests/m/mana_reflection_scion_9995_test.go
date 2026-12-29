package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9995: seed 15311000 T10. Mana Reflection, an Island, a Forest and two
// Eldrazi Scions make exactly six: the two lands are doubled (UU GG) and
// each Scion's sacrifice adds {C} (not a tap, so not doubled). The cast
// of a {5}{U} spell was offered and the auto-tapper refused it.
func TestManaReflectionIslandForestTwoScionsPayFiveU9995(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Mana Reflection", "Enchantment", effectstest.ManaReflectionOracle, false)
	effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	scions := []uuid.UUID{
		effectstest.SeatToken(g, me.ID, effects.B28EldraziScionToken()),
		effectstest.SeatToken(g, me.ID, effects.B28EldraziScionToken()),
	}
	spell := effectstest.HandSpell(me, "Deepfathom Skulker", "Creature — Eldrazi", "{5}{U}")

	if _, ok := effectstest.PlansFor(t, g, me, "{5}{U}"); !ok {
		t.Fatalf("the planner finds no payment for {5}{U}")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("auto-tap cast of {5}{U}: %v (pool %d)", err, me.ManaPool.Total())
	}
	for _, id := range scions {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			t.Errorf("Scion %v survived a cast it had to pay for", id)
		}
	}
	if got := me.ManaPool.Total(); got != 0 {
		t.Errorf("post-spend pool: %d mana left, want 0", got)
	}
}

// The other side of #9995: with one Scion the board makes five, so the
// planner must not find a {5}{U} payment. Before the fix it priced the
// Scion's sacrifice as a doubled tap and planned three sources for six.
func TestManaReflectionDoesNotDoubleAScionsSacrifice9995(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Mana Reflection", "Enchantment", effectstest.ManaReflectionOracle, false)
	effectstest.PushLandFor(g, me.ID, "Island", "Basic Land — Island")
	effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	scion := effectstest.SeatToken(g, me.ID, effects.B28EldraziScionToken())

	if plan, ok := effectstest.PlansFor(t, g, me, "{5}{U}"); ok {
		t.Fatalf("planned %d sources for {5}{U} off five mana", len(plan))
	}
	if _, ok := effectstest.PlansFor(t, g, me, "{4}{U}"); !ok {
		t.Fatalf("UU GG plus the Scion's C pays {4}{U}")
	}
	spell := effectstest.HandSpell(me, "Deepfathom Skulker", "Creature — Eldrazi", "{5}{U}")
	effectstest.RefusedForMana(t, g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}), "{5}{U} off five mana")
	if _, ok := effectstest.BattlefieldCard(g, scion); !ok {
		t.Errorf("a refused cast sacrificed the Scion")
	}
}
