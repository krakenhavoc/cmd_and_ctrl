package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A creature spell's `*` power is what its own characteristic-defining
// ability says, in every zone (CR 208.2a, 604.3), so Goreclaw discounts
// Ashaya while its controller has four or more lands, and not before.
func TestGoreclawReadsAStarPowerOffTheSpellsOwnAbility(t *testing.T) {
	price := func(lands int) int {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Goreclaw, Terror of Qal Sisma", "Legendary Creature — Bear",
			"befb211f-37ca-4083-98d4-9ff1f28be3f2", false)
		for i := 0; i < lands; i++ {
			effectstest.SeedLandOnBattlefield(g, me.ID, "Forest", "Basic Land — Forest")
		}
		base, err := game.ParseCost("{3}{G}{G}")
		if err != nil {
			t.Fatal(err)
		}
		out, err := g.ApplyCostModifiers(base, game.CostQuery{
			Card: game.Card{
				InstanceID: uuid.New(), Name: "Ashaya, Soul of the Wild", TypeLine: "Legendary Creature — Elemental",
				ManaCost: "{3}{G}{G}", OracleID: "162572f2-1757-42e9-bd97-e6bd9a762c0e", Owner: me.ID, Controller: me.ID,
			},
			Controller: me.ID,
			FromZone:   game.ZoneHand,
		})
		if err != nil {
			t.Fatal(err)
		}
		return out.ManaValue()
	}
	if got := price(5); got != 3 {
		t.Errorf("Ashaya with five lands (power 5) costs %d, want 3", got)
	}
	if got := price(3); got != 5 {
		t.Errorf("Ashaya with three lands (power 3) costs %d, want 5", got)
	}
}
