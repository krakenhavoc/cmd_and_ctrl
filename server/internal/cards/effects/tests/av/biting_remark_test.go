package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	bitingRemarkOracle = "10e8700e-a530-4a3f-a2e9-246e9e46ac2b"
	bitingPreordain    = "ac641490-ca14-48d7-8cc4-b69ce984befa"
)

func TestBitingRemarkIsRegisteredFull(t *testing.T) {
	s, ok := effects.Lookup(bitingRemarkOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || s.ScrycastCost != "{0}" || len(s.AlternativeCosts) != 1 {
		t.Fatalf("registered %v, spec %+v", ok, s)
	}
}

func bitingRemarkCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Biting Remark", TypeLine: "Creature — Elemental", ManaCost: "{3}{U}",
		OracleID: bitingRemarkOracle, Power: 3, Toughness: 3, Owner: owner, Controller: owner}
}

// Preordain's scry 2 sees Biting Remark second from the top: it is
// offered, cast for {0} from the library with no mana in the pool, and the
// scry goes on over the other card; the Remark resolves onto the
// battlefield. A card the scry does not see is not offered.
func TestBitingRemarkIsCastForZeroWhileScrying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	remark, unseen := bitingRemarkCard(me.ID), bitingRemarkCard(me.ID)
	var top uuid.UUID
	g.WithWriteLock(func() {
		me.Library.PushTop(unseen)
		me.Library.PushTop(remark)
		top = uuid.New()
		me.Library.PushTop(game.Card{InstanceID: top, Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, remark.InstanceID, game.CastSpellParams{FromZone: "library", Strict: true, AlternativeCost: game.AltCostKeyScrycast}); err == nil {
		t.Fatal("cast from the library with no scry open")
	}
	me.ManaPool = nil
	effectstest.CastCatalogSpell(t, g, "Preordain", "Sorcery", bitingPreordain, nil)
	me.ManaPool = nil
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.ScryChoiceFor(g, me.ID)
	if prompt == nil {
		t.Fatal("Preordain opened no scry")
	}
	var castable []uuid.UUID
	g.ReadSnapshot(func() { castable = g.ScryCastableLocked(me.ID) })
	if len(castable) != 1 || castable[0] != remark.InstanceID {
		t.Fatalf("scry_castable %v, want only the Remark it sees", castable)
	}
	if err := g.CastWhileScrying(me.ID, prompt.ID, unseen.InstanceID, game.CastSpellParams{}); err == nil {
		t.Fatal("a card the scry does not see was cast")
	}
	if err := g.CastWhileScrying(me.ID, prompt.ID, remark.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("scrycast: %v", err)
	}
	if !g.Stack.Contains(remark.InstanceID) || me.Library.Contains(remark.InstanceID) {
		t.Fatal("the Remark is not on the stack")
	}
	after := effectstest.ScryChoiceFor(g, me.ID)
	if after == nil || len(after.ScryCards) != 1 || after.ScryCards[0] != top {
		t.Fatalf("the scry did not go on over the other card: %+v", after)
	}
	if err := g.ResolveScry(after.ID, me.ID, nil, []uuid.UUID{top}); err != nil {
		t.Fatalf("finishing the scry: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(remark.InstanceID) {
		t.Fatal("the Remark did not resolve")
	}
}

// From the hand, the scrycast cost is not on offer.
func TestBitingRemarkFromHandCostsItsManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	remark := bitingRemarkCard(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(remark) })
	me.ManaPool = nil
	if err := g.CastSpell(me.ID, remark.InstanceID, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyScrycast}); err == nil {
		t.Fatal("cast from the hand for its scrycast cost")
	}
}
