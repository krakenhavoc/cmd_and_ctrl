package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func attchkAnswerHost(t *testing.T, g *game.Game, chooser, host uuid.UUID) {
	t.Helper()
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoiceAuraHost {
		t.Fatalf("choices = %+v, want what the Role copy enchants", g.PendingChoices)
	}
	if err := g.ResolveAuraHost(g.PendingChoices[0].ID, chooser, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
		t.Fatalf("ResolveAuraHost: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// CR 303.4f: a token copy of a Role is an Aura entering without a named host,
// so its controller chooses the creature it enchants (Yenna, Redtooth Regent).
func TestYennasCopyOfARoleChoosesACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.SeedBear(g, me.ID)
	yenna := attchkPush(g, me.ID, game.Card{
		Name: "Yenna, Redtooth Regent", TypeLine: "Legendary Creature — Elf Noble", OracleID: "0adede77-5181-4190-8066-4797cefe0189", Power: 4, Toughness: 4,
	})
	attchkRole(t, g, effects.RoleMonster, bear, me.ID)
	attchkSettle(t, g)

	effectstest.FloatMana(t, g, me, "{C}{C}")
	role := effectstest.FindBattlefieldByName(g, "Monster Role")
	if err := g.ActivateCatalogAbility(me.ID, yenna, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(role)}); err != nil {
		t.Fatalf("activate Yenna: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	attchkAnswerHost(t, g, me.ID, yenna)

	if len(effectstest.RolesOn(g, yenna)) != 1 || len(effectstest.RolesOn(g, bear)) != 1 {
		t.Error("want the copy on Yenna and the original still on the Bear")
	}
	if p := effectstest.EffectivePower(t, g, yenna); p != 5 {
		t.Errorf("Yenna's power is %d, want 5 with the Role", p)
	}
}

// Copy Enchantment entering as a copy of a Role is asked the same.
func TestCopyEnchantmentAsARoleChoosesACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	first, second := effectstest.SeedBear(g, me.ID), effectstest.SeedBear(g, me.ID)
	attchkRole(t, g, effects.RoleMonster, first, me.ID)
	attchkSettle(t, g)

	effectstest.CastCatalogSpell(t, g, "Copy Enchantment", "Enchantment", "87bc0b1f-49ef-4c06-9049-2c148b467882", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) != 1 {
		t.Fatalf("choices = %+v, want what to copy", g.PendingChoices)
	}
	role := effectstest.FindBattlefieldByName(g, "Monster Role")
	if err := g.ResolveCopyTarget(g.PendingChoices[0].ID, me.ID, role); err != nil {
		t.Fatalf("ResolveCopyTarget: %v", err)
	}
	attchkAnswerHost(t, g, me.ID, second)
	if len(effectstest.RolesOn(g, first)) != 1 || len(effectstest.RolesOn(g, second)) != 1 {
		t.Error("want one Role on each Bear")
	}
}
