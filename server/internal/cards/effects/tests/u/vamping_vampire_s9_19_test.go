package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// vamping_vampire_s9_19_test.go — Vamping Vampire (GAP9 seam S9-19, batch
// h031, #6479): stall counters gathered in exile, read as it enters.

const s919Vampire = "b71c544b-ba8f-4924-848d-fa0e897dfe94"

func TestS919VampingVampireIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(s919Vampire)
	if !ok || spec.Name != "Vamping Vampire" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Vamping Vampire: %v %+v", ok, spec.Completeness)
	}
}

// s919CastFiller casts a vanilla sorcery from p's hand and lets it, and
// anything it triggered, resolve.
func s919CastFiller(t *testing.T, g *game.Game, p *game.Player) {
	t.Helper()
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the filler: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func s919Exiled(g *game.Game, id uuid.UUID) game.Card {
	for _, c := range g.Exile.Cards {
		if c.InstanceID == id {
			return c
		}
	}
	return game.Card{}
}

func s919DamageOn(g *game.Game, id uuid.UUID) int {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.DamageMarked
		}
	}
	return -1
}

func TestS919VampingVampireGathersStallCountersWhilePlottedAndSpendsThemAsItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 1, 5)
	vamp := effectstest.PlotHandCard(me, "Vamping Vampire", "Creature — Vampire Advisor", "{2}{B}", s919Vampire, 2, 2)
	effectstest.AdvanceToMainOf(t, g, seat)
	me.ManaPool.AddMana(game.ManaToken{Color: "B"}, game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	if err := g.PerformSpecialAction(me.ID, vamp, game.SpecialActionPlot, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("plot: %v", err)
	}
	s919CastFiller(t, g, me)
	s919CastFiller(t, g, me)
	if got := s919Exiled(g, vamp).Counters["stall"]; got != 2 {
		t.Fatalf("%d stall counters after two spells, want 2", got)
	}
	effectstest.ToNextTurnMainOf(t, g, seat)
	s919CastFiller(t, g, me)
	if got := s919Exiled(g, vamp).Counters["stall"]; got != 3 {
		t.Fatalf("%d stall counters after a third spell, want 3", got)
	}
	me.ManaPool = nil
	if err := g.CastSpell(me.ID, vamp, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Fatalf("cast the plotted Vampire: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetIfOpen(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(vamp) {
		t.Fatal("the Vampire did not enter")
	}
	if c, _ := g.LookupCardForEffect(vamp); c.Counters["stall"] != 0 {
		t.Errorf("the Vampire kept %d stall counters on the battlefield", c.Counters["stall"])
	}
	if got := s919DamageOn(g, victim); got != 3 {
		t.Errorf("the target has %d damage, want the 3 stall counters' worth", got)
	}
}

func TestS919VampingVampireCastFromHandDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 1, 5)
	vamp := effectstest.PlotHandCard(me, "Vamping Vampire", "Creature — Vampire Advisor", "{2}{B}", s919Vampire, 2, 2)
	effectstest.AdvanceToMainOf(t, g, seat)
	// Spells cast while it is in hand put nothing on it.
	s919CastFiller(t, g, me)
	me.ManaPool.AddMana(game.ManaToken{Color: "B"}, game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	if err := g.CastSpell(me.ID, vamp, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast from hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetIfOpen(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s919DamageOn(g, victim); got != 0 {
		t.Errorf("the target has %d damage from a Vampire cast from hand, want 0", got)
	}
}
