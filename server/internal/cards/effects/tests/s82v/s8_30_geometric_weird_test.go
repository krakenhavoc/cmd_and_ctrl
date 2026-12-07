package testss82v

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_geometric_weird_test.go — seam S8-30 (#6479): the turn's high-water
// mark of distinct sources on the stack, and Geometric Weird reading it.

const s830Weird = "e98a32a0-678e-4410-a8ce-6b062c16c319"

func TestS830StackSourcesHighCountsDistinctSourcesAtOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	// Two spells on the stack at once: the second is cast in response.
	a := effectstest.PushCatalogHandCard(me, "Opt", "Instant", "")
	b := effectstest.PushCatalogHandCard(me, "Shock", "Instant", "")
	for _, id := range []uuid.UUID{a, b} {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{ForceCast: true}); err != nil {
			t.Fatal(err)
		}
	}
	g.WithWriteLock(func() {
		if n := g.MostStackSourcesThisTurnForEffect(); n != 2 {
			t.Errorf("high-water mark %d, want 2", n)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if n := g.MostStackSourcesThisTurnForEffect(); n != 2 {
			t.Errorf("after resolving, high-water mark %d, want it kept at 2", n)
		}
	})
}

func TestS830GeometricWeirdBecomesTheTurnsMarkAtEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	weird := effectstest.PushCatalogPermanent(g, me.ID, "Geometric Weird", "Creature — Weird", s830Weird, false)
	for _, name := range []string{"Opt", "Shock", "Spell Pierce"} {
		id := effectstest.PushCatalogHandCard(me, name, "Instant", "")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{ForceCast: true}); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, weird).Effective(); c.Power != 3 || c.Toughness != 3 {
		t.Errorf("Geometric Weird is %d/%d, want 3/3", c.Power, c.Toughness)
	}
}

func TestS830GeometricWeirdDeclinedStaysOneOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	weird := effectstest.PushCatalogPermanent(g, me.ID, "Geometric Weird", "Creature — Weird", s830Weird, false)
	before := effectstest.LayeredCard(t, g, weird).Effective()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, weird).Effective(); c.Power != before.Power || c.Toughness != before.Toughness {
		t.Errorf("declined, Geometric Weird changed to %d/%d", c.Power, c.Toughness)
	}
}
