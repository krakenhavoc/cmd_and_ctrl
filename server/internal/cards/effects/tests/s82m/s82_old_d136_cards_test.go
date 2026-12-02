package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d136_cards_test.go — Mystery Booster 2 playtest cards, gap batch d136
// (#5465). Every test plays the real catalog entry through the engine.

const (
	oldD136Narod   = "f1922d10-aa31-4767-ba57-438825d451c0"
	oldD136Mothers = "23b9a4af-e531-4897-9b3f-b944890c51a0"
)

func TestOldD136CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD136Narod:   "Narod, the Beige Flower",
		oldD136Mothers: "Mothers Yamazaki",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD136Fatty is a 5/5 with the given printed mana cost on `owner`'s side.
func oldD136Fatty(g *game.Game, owner uuid.UUID, cost string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Fatty", TypeLine: "Creature — Beast", ManaCost: cost,
		Power: 5, Toughness: 5, Owner: owner, Controller: owner,
	})
}

func TestOldD136NarodMakesEveryCreatureAssignDamageByManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Narod, the Beige Flower", "Legendary Creature — Plant Rogue", oldD136Narod, 0, 5)
	mine := oldD136Fatty(g, me.ID, "{1}{G}")
	theirs := oldD136Fatty(g, opp.ID, "{3}")
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.LayeredCard(t, g, id).Effective().DamageByManaValue {
			t.Error("a creature does not assign damage by mana value")
		}
	}
	life := opp.Life
	effectstest.BrAttack(t, g, mine)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != life-2 {
		t.Errorf("a 5/5 with mana value 2 dealt %d, want 2", life-opp.Life)
	}
}

func TestOldD136ATokenAssignsNoDamageUnderNarod(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Narod, the Beige Flower", "Legendary Creature — Plant Rogue", oldD136Narod, 0, 5)
	token := oldD136Fatty(g, me.ID, "")
	life := opp.Life
	effectstest.BrAttack(t, g, token)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != life {
		t.Errorf("a creature with mana value 0 dealt %d, want 0", life-opp.Life)
	}
}

func TestOldD136WithoutNarodPowerIsAssigned(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := oldD136Fatty(g, me.ID, "{1}{G}")
	life := opp.Life
	effectstest.BrAttack(t, g, mine)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if opp.Life != life-5 {
		t.Errorf("a 5/5 dealt %d, want 5", life-opp.Life)
	}
}

func oldD136Mother(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Mothers Yamazaki", "Legendary Creature — Human Samurai", oldD136Mothers, 2, 2)
}

func oldD136AskedLegendRule(g *game.Game, who uuid.UUID) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceLegendRule && c.Chooser == who {
			return true
		}
	}
	return false
}

func TestOldD136MothersYamazakiTwoControlledAreExemptAndPumpSamurai(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a, b := oldD136Mother(g, me.ID), oldD136Mother(g, me.ID)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(a) || !g.Battlefield.Contains(b) || oldD136AskedLegendRule(g, me.ID) {
		t.Fatal("exactly two Mothers Yamazaki: the legend rule doesn't apply to them")
	}
	for _, id := range []uuid.UUID{a, b} {
		// Each of the two gives every Samurai +2/+2, and each is a Samurai: 2/2 + 2 x (+2/+2).
		if p, tt := effectstest.EffectivePTOf(t, g, id); p != 6 || tt != 6 {
			t.Errorf("a Mothers Yamazaki is %d/%d, want 6/6", p, tt)
		}
		for _, kw := range []string{"vigilance", "haste"} {
			if !effectstest.HasKeywordOf(g, id, kw) {
				t.Errorf("a Mothers Yamazaki lacks %s", kw)
			}
		}
	}
	other := effectstest.B12Push(g, me.ID, "Bushi", "Creature — Human Samurai", "", 1, 1)
	if p, tt := effectstest.EffectivePTOf(t, g, other); p != 5 || tt != 5 || !effectstest.HasKeywordOf(g, other, "haste") {
		t.Errorf("another Samurai you control is %d/%d, want 5/5 with haste (two +2/+2)", p, tt)
	}
	notSamurai := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if p, _ := effectstest.EffectivePTOf(t, g, notSamurai); p != 2 {
		t.Errorf("a Bear got the Samurai pump: power %d", p)
	}
	theirs := effectstest.B12Creature(g, g.Seats[1].ID, "Their Samurai", "Creature — Human Samurai", 1, 1)
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 1 {
		t.Errorf("an opponent's Samurai got the pump: power %d", p)
	}
}

func TestOldD136MothersYamazakiAThirdOfYoursSwitchesItOff(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := oldD136Mother(g, me.ID)
	if p, tt := effectstest.EffectivePTOf(t, g, a); p != 2 || tt != 2 {
		t.Errorf("a lone Mothers Yamazaki is %d/%d, want 2/2", p, tt)
	}
	oldD136Mother(g, me.ID)
	oldD136Mother(g, me.ID)
	g.RunStateChecksForTest()
	if !oldD136AskedLegendRule(g, me.ID) {
		t.Error("with three of mine the legend rule applies: I must choose which to keep")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, a); p != 2 {
		t.Errorf("with three the Samurai pump is on: power %d", p)
	}
}

func TestOldD136MothersYamazakiAnOpponentsCopyIsNotCounted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a, b := oldD136Mother(g, me.ID), oldD136Mother(g, me.ID)
	oldD136Mother(g, opp.ID)
	g.RunStateChecksForTest()
	if !g.Battlefield.Contains(a) || !g.Battlefield.Contains(b) || oldD136AskedLegendRule(g, me.ID) {
		t.Error("I control exactly two: the legend rule doesn't apply to them even with an opponent's third")
	}
	if p, _ := effectstest.EffectivePTOf(t, g, a); p != 6 {
		t.Errorf("my pump is off because of an opponent's copy: power %d, want 6", p)
	}
}

func TestOldD136MothersYamazakiPartnersWithItself(t *testing.T) {
	spec, _ := effects.Lookup(oldD136Mothers)
	found := false
	for _, tr := range spec.Triggered {
		if effects.IsPartnerWithRow(tr) {
			found = true
		}
	}
	if !found {
		t.Error("Mothers Yamazaki has no partner-with entry trigger")
	}
}
