package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_covert_blue_mage_test.go — S82 seam S9-01 (#6479): The Covert Blue
// Mage's entry makes Covert Sunglasses, a colorless Equipment artifact
// token its text defines; equipped for {2}{W/U}, the creature can't be
// blocked, and equip can't be paid without white or blue.

const covertBlueMageOracle = "c51a0ccb-220d-46f6-9813-62f2d36356a5"

func TestTheCovertBlueMageMakesCovertSunglasses(t *testing.T) {
	spec, ok := effects.Lookup(covertBlueMageOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	if effects.SelfDefinedTokens["Covert Sunglasses"] != covertBlueMageOracle {
		t.Fatal("Covert Sunglasses is not recorded as defined by The Covert Blue Mage")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "The Covert Blue Mage", "Legendary Creature — Human Rogue", covertBlueMageOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)

	var glasses uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Covert Sunglasses" {
				glasses = c.InstanceID
				if !c.IsToken() || c.Controller != me.ID || len(c.Colors) != 0 || !c.IsArtifact() || !c.HasSubtype("Equipment") || c.IsCreature() {
					t.Errorf("Covert Sunglasses is %+v", c)
				}
			}
		}
	})
	if glasses == uuid.Nil {
		t.Fatal("no Covert Sunglasses token")
	}

	bear := effectstest.SeedBear(g, me.ID)
	effectstest.FillPool(me, 3)
	err := g.ActivateCatalogAbility(me.ID, glasses, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
	if err == nil {
		t.Fatal("equip {2}{W/U} was paid with three colorless mana")
	}
	me.ManaPool.EmptyPool()
	effectstest.FillPool(me, 2)
	effectstest.FillPoolColored(me, "U", 1)
	if err := g.ActivateCatalogAbility(me.ID, glasses, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertRestrictions(t, g, bear, game.CantBeBlocked)
}
