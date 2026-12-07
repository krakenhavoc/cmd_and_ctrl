package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gilded Ambusher (seam S8-08, #6479): each opponent answers their own leg
// of the permanents pick.

const gaOracle = "311232a4-b7b7-4c08-a14a-98518ef39af0"

func gaPermanent(g *game.Game, owner uuid.UUID, name, cost string, token bool) uuid.UUID {
	tl := "Artifact"
	if token {
		tl = "Token Artifact"
	}
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: tl, ManaCost: cost, Owner: owner, Controller: owner,
	})
}

// gaLibrary replaces p's library with lands and, if cost is set, one nonland
// card with that mana cost, returned.
func gaLibrary(g *game.Game, p *game.Player, cost string) uuid.UUID {
	var spell uuid.UUID
	g.WithWriteLock(func() {
		p.Library.Cards = nil
		for range 5 {
			effectstest.PushLibraryCardForTest(p, game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: p.ID, Controller: p.ID})
		}
		if cost != "" {
			spell = uuid.New()
			effectstest.PushLibraryCardForTest(p, game.Card{InstanceID: spell, Name: "Their Spell", TypeLine: "Sorcery", ManaCost: cost, Owner: p.ID, Controller: p.ID})
		}
		for range 5 {
			effectstest.PushLibraryCardForTest(p, game.Card{InstanceID: uuid.New(), Name: "Swamp", TypeLine: "Basic Land — Swamp", Owner: p.ID, Controller: p.ID})
		}
	})
	return spell
}

func TestGildedAmbusherIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(gaOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Gilded Ambusher: registered %v, %v", ok, spec.Completeness)
	}
}

func TestGildedAmbusherEachOpponentExilesTheirOwnPickAndARandomCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a, b, c := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	ambusher := effectstest.PushCatalogPermanent(g, me.ID, "Gilded Ambusher", "Enchantment Creature — Lizard Glimmer", gaOracle, false)
	fodder := gaPermanent(g, me.ID, "Fodder", "{1}", false)
	aRock := gaPermanent(g, a.ID, "A Rock", "{3}", false)
	aGem := gaPermanent(g, a.ID, "A Gem", "{1}", false)
	aToken := gaPermanent(g, a.ID, "A Token", "", true)
	bRock := gaPermanent(g, b.ID, "B Rock", "{2}", false)
	bToken := gaPermanent(g, b.ID, "B Token", "", true)
	aSpell := gaLibrary(g, a, "{2}{B}")
	bSpell := gaLibrary(g, b, "{B}")
	gaLibrary(g, c, "")
	lifeA, lifeB, lifeC := a.Life, b.Life, c.Life

	effectstest.AttackWithTrigger(t, g, ambusher, a.ID, uuid.Nil)
	effectstest.AnswerOwnPermanents(t, g, me.ID, fodder)
	if g.Battlefield.Contains(fodder) {
		t.Fatal("the sacrifice did not happen")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, b.ID) != nil {
		t.Error("the opponent with one nonland, nontoken permanent was asked")
	}
	ch := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, a.ID)
	if ch == nil {
		t.Fatal("the opponent with two was not asked to choose their own")
	}
	if err := g.ResolveChooseCards(ch.ID, a.ID, []uuid.UUID{aToken}); err == nil {
		t.Fatal("a token was accepted")
	}
	if err := g.ResolveChooseCards(ch.ID, a.ID, []uuid.UUID{aRock}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"A Rock": aRock, "B Rock": bRock} {
		if g.Battlefield.Contains(id) {
			t.Errorf("%s was not exiled", name)
		}
	}
	for name, id := range map[string]uuid.UUID{"A Gem": aGem, "A Token": aToken, "B Token": bToken} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("%s left the battlefield", name)
		}
	}
	if a.Library.Contains(aSpell) || b.Library.Contains(bSpell) {
		t.Error("the random nonland library card was not exiled")
	}
	if a.Library.Size() != 10 || b.Library.Size() != 10 || c.Library.Size() != 10 {
		t.Errorf("libraries %d/%d/%d, want only the nonland card gone", a.Library.Size(), b.Library.Size(), c.Library.Size())
	}
	if a.Life != lifeA-6 || b.Life != lifeB-3 || c.Life != lifeC {
		t.Errorf("life A %d→%d (want -6), B %d→%d (want -3), C %d→%d (want 0)", lifeA, a.Life, lifeB, b.Life, lifeC, c.Life)
	}
}

func TestGildedAmbusherDoesNothingWithoutTheSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, a := g.Seats[0], g.Seats[1]
	ambusher := effectstest.PushCatalogPermanent(g, me.ID, "Gilded Ambusher", "Enchantment Creature — Lizard Glimmer", gaOracle, false)
	gaPermanent(g, me.ID, "Fodder", "{1}", false)
	rock := gaPermanent(g, a.ID, "A Rock", "{3}", false)
	gaLibrary(g, a, "{2}{B}")
	effectstest.AttackWithTrigger(t, g, ambusher, a.ID, uuid.Nil)
	effectstest.AnswerOwnPermanents(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(rock) || a.Library.Size() != 11 {
		t.Error("declining the sacrifice still exiled")
	}
}
