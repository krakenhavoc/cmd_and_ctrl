package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 702.62a, 702.62c: suspending needs "if you could begin to cast this card",
// so an effect that prohibits the cast prohibits the suspend.

func suspendProhibitedHand(p *game.Player, name, typeLine, cost, oracle string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
		Layout: "normal", Owner: p.ID, Controller: p.ID, KnownBy: map[uuid.UUID]bool{p.ID: true}})
	return id
}

func TestRiftBoltIsNotSuspendedOnceRuleOfLawStopsItsCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Rule of Law", "Enchantment", "53e88e64-6f82-4154-a66e-6aeb0154b368", false)
	spell := suspendProhibitedHand(me, "Plain", "Artifact", "{0}", "")
	first := suspendProhibitedHand(me, "Rift Bolt", "Sorcery", "{2}{R}", "2b8afa9f-4236-4c02-a8d5-3c145caecfd6")
	second := suspendProhibitedHand(me, "Rift Bolt", "Sorcery", "{2}{R}", "2b8afa9f-4236-4c02-a8d5-3c145caecfd6")
	// No spell cast yet: the first one may still be suspended, which is not a cast.
	if err := g.PerformSpecialAction(me.ID, first, game.SpecialActionSuspend, game.SpecialActionParams{}); err != nil {
		t.Fatalf("suspend with no spell cast this turn: %v", err)
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.PerformSpecialAction(me.ID, second, game.SpecialActionSuspend, game.SpecialActionParams{}); err == nil {
		t.Error("Rift Bolt was suspended after a spell under Rule of Law (CR 702.62c)")
	}
}

func TestAnInstantIsNotSuspendedAtInstantSpeedUnderAnOpposingTeferi(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Teferi, Time Raveler", "Legendary Planeswalker — Teferi",
		"ae7604bb-4818-45a3-960c-cf3d83f15964", false)
	card := suspendProhibitedHand(opp, "Suspended Sentence", "Instant", "{3}{B}", "98641070-93bd-4088-90cb-956c2b21979e")
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if err := g.PerformSpecialAction(opp.ID, card, game.SpecialActionSuspend, game.SpecialActionParams{}); err == nil {
		t.Error("an instant was suspended on another player's turn under Teferi, Time Raveler (CR 702.62c)")
	}
}
