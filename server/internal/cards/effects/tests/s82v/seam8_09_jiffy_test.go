package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_jiffy_test.go — Jiffy, Vehicle Repairer (S82 seam S8-09,
// #6479): "Vehicles in your graveyard have jump-start. Spells you cast
// with jump-start aren't exiled."

const (
	s809JiffyOracle = "e2d3f61d-760c-4ec4-bcf6-76279f7b7b09"
	// Radical Idea prints jump-start.
	s809RadicalIdeaOracle = "fd51dce2-8e8a-4686-910e-1bbc2825d190"
)

func s809Jiffy(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, owner, "Jiffy, Vehicle Repairer", "Legendary Creature — Dwarf Artificer", s809JiffyOracle, false)
}

func s809GraveCard(t *testing.T, g *game.Game, name, typeLine, cost string) uuid.UUID {
	t.Helper()
	id := effectstest.SeedGraveyardCard(t, g, name, typeLine, "")
	effectstest.SetManaCost(g, g.Seats[g.Turn.ActiveSeat], id, cost)
	return id
}

func TestS809JiffyGivesGraveyardVehiclesJumpStartAndTheyStay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	s809Jiffy(g, me.ID)
	cart := s809GraveCard(t, g, "Junk Cart", "Artifact — Vehicle", "{2}")
	rock := s809GraveCard(t, g, "Plain Rock", "Artifact", "{2}")
	effectstest.AdvanceToMain(t, g)
	offers := effectstest.FlashbackOffers(t, g, me.ID, cart)
	if got, ok := offers[game.AltCostKeyJumpStart]; !ok || got != "{2}" {
		t.Fatalf("the Vehicle's offers %v: want jump-start at its mana cost {2}", offers)
	}
	if _, ok := effectstest.FlashbackOffers(t, g, me.ID, rock)[game.AltCostKeyJumpStart]; ok {
		t.Error("a non-Vehicle artifact has jump-start")
	}
	fodder := effectstest.AvB1Hand(me, game.Card{Name: "Fodder", TypeLine: "Sorcery", ManaCost: "{1}"})
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.CastSpell(me.ID, cart, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: game.AltCostKeyJumpStart}); err == nil {
		t.Fatal("jump-started without discarding a card")
	}
	if err := g.CastSpell(me.ID, cart, game.CastSpellParams{Strict: true, FromZone: "graveyard",
		AlternativeCost: game.AltCostKeyJumpStart, AltCostIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("jump-start the Vehicle: %v", err)
	}
	if !me.Graveyard.Contains(fodder) {
		t.Error("the discarded card is not in the graveyard")
	}
	effectstest.B21SettleStack(t, g)
	if !g.Battlefield.Contains(cart) || g.Exile.Contains(cart) {
		t.Fatal("the jump-started Vehicle was exiled instead of entering (spells you cast with jump-start aren't exiled)")
	}
}

func TestS809JiffyKeepsAPrintedJumpStartSpellOutOfExileOnlyWhileHeStays(t *testing.T) {
	for _, withJiffy := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		if withJiffy {
			s809Jiffy(g, me.ID)
		}
		idea := effectstest.SeedGraveyardCard(t, g, "Radical Idea", "Instant", s809RadicalIdeaOracle)
		effectstest.SetManaCost(g, me, idea, "{1}{U}")
		effectstest.AdvanceToMain(t, g)
		effectstest.Msc18Library(me, 4)
		fodder := effectstest.AvB1Hand(me, game.Card{Name: "Fodder", TypeLine: "Sorcery", ManaCost: "{1}"})
		effectstest.FloatMana(t, g, me, "{C}{U}")
		if err := g.CastSpell(me.ID, idea, game.CastSpellParams{Strict: true, FromZone: "graveyard",
			AlternativeCost: game.AltCostKeyJumpStart, AltCostIDs: []uuid.UUID{fodder}}); err != nil {
			t.Fatalf("jump-start Radical Idea (Jiffy %v): %v", withJiffy, err)
		}
		effectstest.B21SettleStack(t, g)
		if withJiffy && (g.Exile.Contains(idea) || !me.Graveyard.Contains(idea)) {
			t.Error("with Jiffy, the jump-started instant went to exile, not its owner's graveyard")
		}
		if !withJiffy && !g.Exile.Contains(idea) {
			t.Error("without Jiffy, the jump-started instant was not exiled")
		}
	}
}
