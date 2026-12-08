package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	townRazerOracle    = "9696bb23-06f5-47d6-bc67-bff5f483379b"
	townRazerMutavault = "6b3cc59a-7ea5-4eb5-9bf9-5a9c07f80e2b"
)

func townRazerCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	if !ok {
		t.Fatalf("card %v not found", id)
	}
	return c
}

// Cast the Tyrant and aim its enters trigger at `land`.
func townRazerCast(t *testing.T, g *game.Game, land uuid.UUID) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Town-Razer Tyrant", "Creature — Dragon", townRazerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, g.Seats[0].ID)
	if pick == nil {
		t.Fatal("no target prompt for the enters trigger")
	}
	if err := g.ResolvePickTarget(pick.ID, g.Seats[0].ID, game.TargetRef{Kind: game.TargetCard, ID: land}); err != nil {
		t.Fatalf("ResolvePickTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// The land keeps its mana ability, loses the rest, and gains the upkeep
// trigger; its controller who declines the sacrifice takes 2 from it.
func TestTownRazerTyrantBlightsAnOpponentsNonbasicLand(t *testing.T) {
	for _, sacrifice := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		vault := effectstest.PushCatalogPermanent(g, opp.ID, "Mutavault", "Land", townRazerMutavault, false)
		if n := len(game.ActivatedAbilitiesForCard(townRazerCard(t, g, vault))); n == 0 {
			t.Fatal("setup: Mutavault has no activated ability")
		}
		townRazerCast(t, g, vault)
		v := townRazerCard(t, g, vault)
		if n := len(game.ActivatedAbilitiesForCard(v)); n != 0 {
			t.Errorf("Mutavault kept %d non-mana activated abilities", n)
		}
		if n := len(game.ManaAbilitiesForCard(v)); n == 0 {
			t.Error("Mutavault lost its mana ability")
		}
		if n := len(game.TriggersForCard(v)); n != 1 {
			t.Fatalf("Mutavault has %d triggered abilities, want the granted upkeep one", n)
		}

		life := opp.Life
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		label := townRazerDamageLabel
		if sacrifice {
			label = townRazerSacrificeLabel
		}
		effectstest.BlbSTPickOption(t, g, opp.ID, label)
		effectstest.PassPriorityAroundTable(t, g)
		if sacrifice {
			if effectstest.BattlefieldHas(g, vault) || opp.Life != life {
				t.Errorf("sacrifice: land on battlefield %v, life %d (was %d)", effectstest.BattlefieldHas(g, vault), opp.Life, life)
			}
		} else if !effectstest.BattlefieldHas(g, vault) || opp.Life != life-2 {
			t.Errorf("damage: land on battlefield %v, life %d (was %d)", effectstest.BattlefieldHas(g, vault), opp.Life, life)
		}
	}
}

const (
	townRazerSacrificeLabel = "Sacrifice this permanent"
	townRazerDamageLabel    = "Take 2 damage"
)

// A basic land and a land you control are not legal targets.
func TestTownRazerTyrantTargetsOnlyNonbasicLandsYouDontControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	forest := effectstest.PushTypedCard(g, opp.ID, "Forest", "Basic Land — Forest", "")
	mine := effectstest.PushCatalogPermanent(g, me.ID, "Mutavault", "Land", townRazerMutavault, false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Mutavault", "Land", townRazerMutavault, false)
	effectstest.CastCatalogSpell(t, g, "Town-Razer Tyrant", "Creature — Dragon", townRazerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt with a legal target on the table")
	}
	for what, id := range map[string]uuid.UUID{"a basic land": forest, "your own land": mine} {
		if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: id}); err == nil {
			t.Errorf("%s was accepted as the target", what)
		}
	}
}
