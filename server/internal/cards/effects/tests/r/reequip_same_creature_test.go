package testsr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// reequip_same_creature_test.go — CR 701.3b: attaching an Equipment to the
// creature it is already on does nothing, so it gets no new timestamp
// (CR 701.3c, CR 613.7e). Abilities the creature lost after it was equipped
// don't come back.

const (
	reequipEmbercleave = "4d6120d6-fcce-40bc-9fc6-e1f5beb6c728"
	reequipKenrith     = "a492a323-df8a-40fd-bff0-50091baa7700"
)

func reequipHasDoubleStrike(g *game.Game, id uuid.UUID) bool {
	c, _ := effectstest.BattlefieldCard(g, id)
	return game.HasKeyword(&c, "double strike")
}

func reequipActivate(t *testing.T, g *game.Game, me *game.Player, equipment, host uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, equipment, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(host)}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AttachedTo(t, g, equipment, host) {
		t.Fatal("the Equipment is not on the creature")
	}
}

func TestReequippingTheSameCreatureDoesNotBringBackLostAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.SeedBear(g, me.ID)
	ox := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 2, 4)
	cleave := effectstest.SeedEquipment(g, me.ID, "Embercleave", reequipEmbercleave)
	effectstest.AdvanceToMain(t, g)
	reequipActivate(t, g, me, cleave, bear)
	if !reequipHasDoubleStrike(g, bear) {
		t.Fatal("setup: the equipped creature has no double strike")
	}

	aura := game.Card{InstanceID: uuid.New(), Name: "Kenrith's Transformation", OracleID: reequipKenrith,
		TypeLine: "Enchantment — Aura", ManaCost: "{1}{G}", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(aura)
	if err := g.CastSpell(me.ID, aura.InstanceID, game.CastSpellParams{Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("cast Kenrith's Transformation: %v", err)
	}
	for i := 0; i < 6 && !effectstest.StackFullyEmpty(g); i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if reequipHasDoubleStrike(g, bear) {
		t.Fatal("setup: the transformed creature kept double strike")
	}

	reequipActivate(t, g, me, cleave, bear)
	if reequipHasDoubleStrike(g, bear) {
		t.Error("equipping the creature Embercleave is already on gave double strike back")
	}

	// Moving it away and back is two attaches, with new timestamps.
	reequipActivate(t, g, me, cleave, ox)
	reequipActivate(t, g, me, cleave, bear)
	if !reequipHasDoubleStrike(g, bear) {
		t.Error("Embercleave moved off and back on gives no double strike")
	}
}
