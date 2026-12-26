package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_mimic_vat_8298_test.go — #8298, ADR 0018's
// forty-third amendment: Mimic Vat's "you may exile that card. If you do,
// return each other card exiled with Mimic Vat to its owner's graveyard"
// declares its footprint (game.FootprintExileDeadCardWithSource), so one
// death under Mimic Vat beside a drain goes on with no prompt. Two deaths
// under one Vat still ask: which card stays imprinted depends on the
// order.

const t8298MimicVatOracle = "6ebdc9f3-6b23-4716-8011-48f00d7e30c8"

func TestMimicVatDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(t8298MimicVatOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintExileDeadCardWithSource {
		t.Errorf("Mimic Vat: %d rows (first footprint %v), want one row that exiles the dead card with it", len(rows), firstFootprint(rows))
	}
}

// t8298Settle passes priority until the stack is empty, aiming Blood
// Artist at the next seat, saying yes to Mimic Vat and taking an order
// prompt as offered. It returns the first order prompt.
func t8298Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			if first == nil {
				cp := *ch
				first = &cp
			}
			if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ch.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if pickBloodArtistTarget(t, g) {
			continue
		}
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceTriggerPrompt {
				if err := g.ResolveTriggerPrompt(c.ID, c.Chooser, true); err != nil {
					t.Fatalf("Mimic Vat's yes: %v", err)
				}
				answered = true
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

// One of an opponent's creatures dies with Mimic Vat and Blood Artist on
// my side: the imprint touches the dead card and the Vat, the drain only
// life totals, so every order is the same game.
func TestOneDeathUnderMimicVatAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	vat := effectstest.PushCatalogPermanent(g, me.ID, "Mimic Vat", "Artifact", t8298MimicVatOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	// A card the Vat exiled before: the imprint sends it back.
	old := uuid.New()
	g.WithWriteLock(func() {
		var epoch int
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == vat {
				epoch = c.ObjectEpoch
			}
		}
		g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: old, Name: "Old Giant", TypeLine: "Creature — Giant",
			Owner: g.Seats[2].ID, Controller: g.Seats[2].ID, ExiledWith: game.PermissionCardRef{ID: vat, Epoch: epoch}})
	})
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	life, oppLife := me.Life, opp.Life
	effectstest.KillCreature(t, g, opp.ID, bear)

	if ch := t8298Settle(t, g); ch != nil {
		t.Fatalf("one death under Mimic Vat and Blood Artist asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+1 || opp.Life != oppLife-1 {
		t.Errorf("life %d → %d and %d → %d, want +1 and -1", life, me.Life, oppLife, opp.Life)
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneExile {
		t.Error("the Bear isn't in exile")
	}
	if z := g.FindCardZoneForEffect(old); z == nil || z.Kind != game.ZoneGraveyard {
		t.Error("the card exiled before isn't in its owner's graveyard")
	}
}

// Two deaths under one Vat beside Blood Artist's drains: the second
// imprint returns the first, so the order picks which card stays. It
// asks, on the Vat. (A batch of the Vat's two items alone is one
// ability's copies, which the #1511 skip doesn't ask about, here or on
// the base.)
func TestTwoDeathsUnderMimicVatAndBloodArtistAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Mimic Vat", "Artifact", t8298MimicVatOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	ch := t8298Settle(t, g)
	if ch == nil {
		t.Fatal("two deaths under Mimic Vat beside Blood Artist didn't ask")
	}
	if ch.TriggerOrderWhy == "" {
		t.Error("the prompt gives no reason")
	}
	t.Logf("asked: %q", ch.TriggerOrderWhy)
}
