package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_cantor_cards_test.go — seam S8-30 (#6479): Cantor of the Refrain's
// graveyard trigger on a warp cast, and the two cards that conjure it.

const (
	s830Cantor    = "567a71f0-2e7c-4f90-b763-d321d04a088c"
	s830Song      = "808ad690-202a-4adf-b38a-499e144f8c06"
	s830Voidcaled = "95608c78-caa5-46e5-90a9-86fb2e14522b"
)

func s830CantorInGraveyard(g *game.Game, p *game.Player) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Cantor of the Refrain", TypeLine: "Creature — Human Pilot", ManaCost: "{B}",
			OracleID: s830Cantor, Power: 2, Toughness: 1, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func s830Devotee() game.Card {
	return game.Card{Name: "Voidcalled Devotee", TypeLine: "Creature — Human Soldier", ManaCost: "{1}{B}{B}", OracleID: s830Voidcaled, Power: 3, Toughness: 3}
}

func TestS830CantorReturnsWhenYouCastASpellForItsWarpCostAndGetsPlusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cantor := s830CantorInGraveyard(g, me)
	effectstest.AvB1Cast(t, g, me, s830Devotee(), game.CastSpellParams{AlternativeCost: "warp"})
	effectstest.PassPriorityAroundTable(t, g)
	if !effects.OnBattlefield(g, cantor) {
		t.Fatal("Cantor did not return from the graveyard")
	}
	if p := effectstest.PowerOf(t, g, cantor); p != 3 {
		t.Errorf("Cantor's power %d, want 3 (2 and a perpetual +1)", p)
	}
	if effectstest.RestrictionsOf(t, g, cantor)&game.CantBlock == 0 {
		t.Error("the returned Cantor can block")
	}
}

func TestS830CantorStaysForACastForTheManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cantor := s830CantorInGraveyard(g, me)
	effectstest.AvB1Cast(t, g, me, s830Devotee(), game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, cantor) {
		t.Error("Cantor returned for a cast that was not for its warp cost")
	}
}

func TestS830CantorIgnoresAnOpponentsWarpCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cantor := s830CantorInGraveyard(g, opp)
	effectstest.AvB1Cast(t, g, me, s830Devotee(), game.CastSpellParams{AlternativeCost: "warp"})
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, cantor) {
		t.Error("an opponent's warp cast returned Cantor")
	}
}

func TestS830CantorOnTheBattlefieldDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cantor := effectstest.PushCatalogPermanent(g, me.ID, "Cantor of the Refrain", "Creature — Human Pilot", s830Cantor, false)
	before := effectstest.PowerOf(t, g, cantor)
	effectstest.AvB1Cast(t, g, me, s830Devotee(), game.CastSpellParams{AlternativeCost: "warp"})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, cantor); p != before {
		t.Errorf("Cantor on the battlefield got +%d from a warp cast", p-before)
	}
}

func TestS830SongOfPointPrimeEdictsAndConjuresCantor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Song of Point Prime", "Sorcery", s830Song, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, bear) {
		t.Error("the opponent did not sacrifice their creature")
	}
	n := 0
	for _, c := range me.Graveyard.Cards {
		if c.Name == "Cantor of the Refrain" && c.OracleID == s830Cantor {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Cantors in the graveyard, want 1", n)
	}
}

func TestS830VoidcalledDevoteeConjuresCantorWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dev := effectstest.PushCatalogPermanent(g, me.ID, "Voidcalled Devotee", "Creature — Human Soldier", s830Voidcaled, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(dev, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range me.Graveyard.Cards {
		found = found || c.Name == "Cantor of the Refrain"
	}
	if !found {
		t.Error("no Cantor was conjured into the graveyard")
	}
}
