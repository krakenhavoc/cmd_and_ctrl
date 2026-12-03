package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f059_test.go — Unknown Event, S82 gap7 batch f059 (#6479).

const (
	f059PoisonRite = "38b832ec-bc5e-4a2d-a031-6d480dad7c43"
	f059Hound      = "31bfb6ca-4455-4e3d-8f0f-e82f71990d61"
)

func TestF059EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f059PoisonRite: "Hidetsugu's Poison Rite", f059Hound: "Hound of Urabrask",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF059PoisonRiteNeedsExactlySevenPoisonCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	cast := func(strict bool) error {
		effectstest.B10AddMana(me, "B", "C", "C", "C")
		c := game.Card{Name: "Hidetsugu's Poison Rite", TypeLine: "Sorcery", ManaCost: "{3}{B}", OracleID: f059PoisonRite,
			InstanceID: uuid.New(), Owner: me.ID, Controller: me.ID}
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		return g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Strict: strict, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	}
	_ = g.AddPlayerCounter(opp.ID, game.CounterPoison, 6)
	if err := cast(true); err == nil {
		t.Error("targeted a player with six poison counters")
	}
	_ = g.AddPlayerCounter(opp.ID, game.CounterPoison, 1)
	if err := cast(true); err != nil {
		t.Fatalf("cast at seven poison counters: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Eliminated {
		t.Error("the player with exactly seven poison counters did not lose")
	}
	// A poison counter added in response makes the target illegal as it resolves.
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	effectstest.AdvanceToMain(t, g2)
	_ = g2.AddPlayerCounter(opp2.ID, game.CounterPoison, 7)
	effectstest.B10AddMana(me2, "B", "C", "C", "C")
	c := game.Card{Name: "Hidetsugu's Poison Rite", TypeLine: "Sorcery", ManaCost: "{3}{B}", OracleID: f059PoisonRite,
		InstanceID: uuid.New(), Owner: me2.ID, Controller: me2.ID}
	g2.WithWriteLock(func() { me2.Hand.PushTop(c) })
	if err := g2.CastSpell(me2.ID, c.InstanceID, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp2.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	_ = g2.AddPlayerCounter(opp2.ID, game.CounterPoison, 1)
	effectstest.PassPriorityAroundTable(t, g2)
	if opp2.Eliminated {
		t.Error("a player with eight poison counters lost to a spell that needs exactly seven")
	}
}

func TestF059HoundReturnsOnceWithAnOilCounterAndGrowsWithIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	hound := effectstest.B12Push(g, me.ID, "Hound of Urabrask", "Creature — Phyrexian", f059Hound, 3, 3)
	if effectstest.HasKeywordOnBattlefield(t, g, hound, "double strike") {
		t.Error("double strike without an oil counter")
	}
	if p := effectstest.EffectivePower(t, g, hound); p != 3 {
		t.Errorf("power without counters = %d, want 3", p)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(hound) })
	effectstest.PassPriorityAroundTable(t, g)
	var back uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == f059Hound && c.Controller == me.ID {
			back = c.InstanceID
		}
	}
	if back == uuid.Nil {
		t.Fatalf("the Hound did not return; graveyard=%d", me.Graveyard.Size())
	}
	if got := effectstest.CounterCount(g, back, "oil"); got != 1 {
		t.Errorf("oil counters = %d, want 1", got)
	}
	if p, tough := effectstest.EffectivePower(t, g, back), effectstest.EffectiveToughness(t, g, back); p != 4 || tough != 4 {
		t.Errorf("returned Hound is %d/%d, want 4/4", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, back, "double strike") {
		t.Error("the returned Hound lacks double strike")
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(back) })
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == f059Hound {
			t.Error("the Hound returned a second time with an oil counter on it")
		}
	}
}
