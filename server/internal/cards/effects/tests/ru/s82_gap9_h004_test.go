package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_h004_test.go — S82 GAP9 batch h004 (#6479).

const gap9H004Bloodbile = "0c6df20b-c553-4910-8d3b-570278cc967a"

func TestGap9H004CardsAreRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, gap9H004Bloodbile, "The Bloodbile Swarm")
}

func gap9H004Swarm(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	swarm := effectstest.B12Push(g, me.ID, "The Bloodbile Swarm", "Legendary Creature — Elemental Insect", gap9H004Bloodbile, 6, 6)
	return g, me, opp, swarm
}

// "Other creatures are Blood artifacts in addition to their other types":
// every other creature, either side's, and not the Swarm.
func TestGap9H004BloodbileSwarmMakesOtherCreaturesBloodArtifacts(t *testing.T) {
	g, me, opp, swarm := gap9H004Swarm(t)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for name, id := range map[string]uuid.UUID{"my Bear": mine, "their Bear": theirs} {
		if !effectstest.HasEffectiveType(t, g, id, "Artifact") || !slices.Contains(effectstest.EffectiveSubtypes(t, g, id), "Blood") {
			t.Errorf("%s is not a Blood artifact: %v %v", name, effectstest.EffectiveTypes(t, g, id), effectstest.EffectiveSubtypes(t, g, id))
		}
		if !slices.Contains(effectstest.EffectiveSubtypes(t, g, id), "Bear") {
			t.Errorf("%s lost its other types", name)
		}
	}
	if effectstest.HasEffectiveType(t, g, swarm, "Artifact") || slices.Contains(effectstest.EffectiveSubtypes(t, g, swarm), "Blood") {
		t.Error("the Swarm itself became a Blood artifact")
	}
}

// The granted Blood ability costs {1}, {T}, a discard and the creature
// itself, and draws a card. Sacrificing the nontoken creature that way
// triggers the Swarm: the card is exiled, perpetually gains prismatic, and
// the Swarm's controller may cast it, paying with mana of any type.
func TestGap9H004BloodbileSwarmGrantedLootAndSacrificeTrigger(t *testing.T) {
	g, me, _, _ := gap9H004Swarm(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].ManaCost = "{1}{G}"
			}
		}
	})
	filler := effectstest.HandCardFull(me, "Filler", "Instant", "{U}", "", nil)
	effectstest.SeedLibrary(me, "Drawn")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{filler}}); err == nil {
		t.Fatal("activated the Blood ability with no mana")
	}
	effectstest.FillPool(me, 1)
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated the Blood ability without discarding a card")
	}
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{filler}}); err != nil {
		t.Fatalf("activate the granted Blood ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !slices.ContainsFunc(me.Hand.Cards, func(c game.Card) bool { return c.Name == "Drawn" }) {
		t.Error("the Blood ability did not draw a card")
	}
	if !effectstest.InExile(g, bear) {
		t.Fatalf("the sacrificed Bear is in %v, want exile", effectstest.ZoneOf(g, bear))
	}
	if !effectstest.InExile(g, filler) && effectstest.ZoneOf(g, filler) != game.ZoneGraveyard {
		t.Errorf("the discarded instant is in %v", effectstest.ZoneOf(g, filler))
	}
	if effectstest.InExile(g, filler) {
		t.Error("a discarded noncreature card was exiled")
	}
	c, _ := effectstest.ExileCard(g, bear)
	if !game.HasPrismatic(&c) {
		t.Error("the exiled card did not gain prismatic")
	}
	// Prismatic: {1}{G} paid with two blue mana.
	effectstest.FillPoolColored(me, "U", 2)
	if err := effectstest.CastFromExile(t, g, me.ID, bear); err != nil {
		t.Fatalf("cast the exiled card with mana of any type: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Error("the cast Bear did not resolve onto the battlefield")
	}
}

// Any player's sacrifice or discard counts, and the card goes to the Swarm's
// controller to cast; a token, a discarded noncreature card and a sacrificed
// noncreature permanent do nothing.
func TestGap9H004BloodbileSwarmWatchesEveryPlayer(t *testing.T) {
	g, me, opp, _ := gap9H004Swarm(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.SacrificeNow(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, theirs) {
		t.Fatalf("their sacrificed creature is in %v, want exile", effectstest.ZoneOf(g, theirs))
	}
	if !effectstest.PermissionLive(g, effectstest.ExiledPermission(g, theirs), me.ID) {
		t.Error("the Swarm's controller may not cast the exiled card")
	}
	if effectstest.PermissionLive(g, effectstest.ExiledPermission(g, theirs), opp.ID) {
		t.Error("the card's owner was given the cast")
	}

	rock := effectstest.B12Push(g, opp.ID, "Rock", "Artifact", "", 0, 0)
	effectstest.SacrificeNow(t, g, opp.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, rock) {
		t.Error("a sacrificed noncreature permanent was exiled")
	}

	beast := uuid.New()
	opp.Hand.Cards = nil
	opp.Hand.PushTop(game.Card{InstanceID: beast, Name: "Beast", TypeLine: "Creature — Beast", ManaCost: "{2}{G}", Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, beast) {
		t.Errorf("a discarded creature card is in %v, want exile", effectstest.ZoneOf(g, beast))
	}
	bolt := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Bolt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() { _ = g.DiscardRandomForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, bolt) {
		t.Error("a discarded instant was exiled")
	}
}
