package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_keyed_8488_test.go — #8488: the offspring
// Zinnia, Valley's Voice gives a creature spell declares its footprint in
// the engine's keyed-body table. The body's real item, made by the engine
// as a creature cast with offspring paid enters, is resolved on a board
// beside an opponent's creature, and the test fails on anything it
// changes or emits outside what the trigger-order check reads off the
// declaration.
func TestGrantedOffspringFootprintDoesOnlyWhatItDeclares(t *testing.T) {
	steps := game.KeyedBodyFootprint(effects.GrantedOffspringTokenBodyKey)
	if len(steps) == 0 {
		t.Fatalf("%q declares no footprint", effects.GrantedOffspringTokenBodyKey)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Zinnia, Valley's Voice", "Legendary Creature — Bird Bard",
		"d8c16a3a-dd9d-410c-a5d5-06339a89970f", false)
	effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
	bear := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Offspring Probe Bear", TypeLine: "Creature — Bear", ManaCost: "{G}{G}",
			Power: 2, Toughness: 2, Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatMana(t, g, me, "{G}{G}{G}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{OptionalCosts: []int{0}, Strict: true}); err != nil {
		t.Fatalf("cast with offspring: %v", err)
	}
	var item *game.StackItem
	for i := 0; i < 16 && item == nil; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		for _, it := range g.StackMeta {
			if it != nil && it.Body == effects.GrantedOffspringTokenBodyKey {
				item = it
			}
		}
	}
	if item == nil {
		t.Fatalf("no %q item on the stack", effects.GrantedOffspringTokenBodyKey)
	}
	resolveWithinDeclaration(t, g, item, steps)
	if tokens, _ := effectstest.CopiesOnBattlefield(g, "Offspring Probe Bear"); len(tokens) != 1 {
		t.Fatalf("%d token copies, want 1", len(tokens))
	}
}

// Suspend's upkeep tick (#8488), its real item on a suspended Mox
// Tantalite with three time counters.
func TestSuspendTickFootprintDoesOnlyWhatItDeclares(t *testing.T) {
	steps := game.KeyedBodyFootprint("suspend/tick")
	if len(steps) == 0 {
		t.Fatal(`"suspend/tick" declares no footprint`)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
	mox := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: mox, Name: "Mox Tantalite", TypeLine: "Artifact",
			OracleID: "cc319819-68f9-4c1e-8d60-25a5e3e50669", Owner: me.ID, Controller: me.ID,
			Counters: map[string]int{game.CounterTime: 3}})
		g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: me.ID})
	})
	var item *game.StackItem
	for i := 0; i < 16 && item == nil; i++ {
		for _, it := range g.StackMeta {
			if it != nil && it.Body == "suspend/tick" {
				item = it
			}
		}
		if item == nil {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
	}
	if item == nil {
		t.Fatal(`no "suspend/tick" item on the stack`)
	}
	resolveWithinDeclaration(t, g, item, steps)
	g.ReadSnapshot(func() {
		for i := range g.Exile.Cards {
			if c := g.Exile.Cards[i]; c.InstanceID == mox && c.Counters[game.CounterTime] != 2 {
				t.Errorf("the Mox has %d time counters, want 2", c.Counters[game.CounterTime])
			}
		}
	})
}

// Evoke's sacrifice (#9881), its real item on an evoked Mulldrifter: the
// Mulldrifter's own "draw two" is resolved first, so only the sacrifice is
// held to the declaration.
func TestEvokeSacrificeFootprintDoesOnlyWhatItDeclares(t *testing.T) {
	steps := game.KeyedBodyFootprint("evoke/sacrifice")
	if len(steps) == 0 {
		t.Fatal(`"evoke/sacrifice" declares no footprint`)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
	effectstest.PushLands(g, me.ID, 3)
	id := effectstest.CastWithAltCost(t, g, "Mulldrifter", "Creature — Elemental", effectstest.MulldrifterOracle, "evoke")
	var item *game.StackItem
	for i := 0; i < 16 && item == nil; i++ {
		for _, it := range g.StackMeta {
			if it != nil && it.Body == "evoke/sacrifice" {
				item = it
			}
		}
		if item == nil {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
	}
	if item == nil {
		t.Fatal(`no "evoke/sacrifice" item on the stack`)
	}
	resolveWithinDeclaration(t, g, item, steps)
	if !me.Graveyard.Contains(id) {
		t.Fatal("the evoked Mulldrifter was not sacrificed")
	}
}
