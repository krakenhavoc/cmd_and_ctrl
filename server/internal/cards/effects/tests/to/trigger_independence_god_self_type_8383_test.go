package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_god_self_type_8383_test.go — #8383: a Theros God's
// "isn't a creature unless your devotion …" is a layer-4 static, and the
// trigger-order check read any layer-4 static as one that could make an
// entering token a creature or a land. That turned off every entry filter
// with a God in play. The God's static applies to the God alone
// (StaticAbility.SelfOnly), which a token entering never is.

const t65PurphorosOracle = "4fdbbec2-e921-4b63-958d-f9ba1e417197"

// Prosperous Innkeeper enters beside Purphoros, Soul Warden and Impact
// Tremors: Purphoros, Warden and Tremors see the Innkeeper, and none of
// them sees its Treasure, so every order is the same game.
func TestATreasureBesideAGodDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", t65PurphorosOracle, false)
	t61WardenAndTremors(g, me)
	effectstest.ToMain(t, g)
	oppLife := opp.Life
	t61CastCreature(t, g, "Prosperous Innkeeper", "Creature — Halfling Citizen", effectstest.B13ProsperousInnkeeperOracle)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Prosperous Innkeeper's Treasure beside Purphoros, Soul Warden and Impact Tremors asked: %q", ch.TriggerOrderWhy)
	}
	// Purphoros's 2 and Impact Tremors' 1 for the Innkeeper; nothing for the Treasure.
	if opp.Life != oppLife-3 {
		t.Errorf("opponent's life %d → %d, want -3", oppLife, opp.Life)
	}
}

// A static that can type the token still keeps the prompt beside a God.
func TestAGodBesideATypeChangerStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", t65PurphorosOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "March of the Machines", "Enchantment", t61MarchOracle, false)
	t61AttendantAndTremors(g, me)
	effectstest.ToMain(t, g)
	t61CastCreature(t, g, "Prosperous Innkeeper", "Creature — Halfling Citizen", effectstest.B13ProsperousInnkeeperOracle)
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("under March of the Machines the Treasure is a creature, and the batch did not ask")
	}
}
