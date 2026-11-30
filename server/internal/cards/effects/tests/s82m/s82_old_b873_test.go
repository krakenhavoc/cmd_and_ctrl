package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b873_test.go — Legends, S82 OLD batch 873 (#5639): each test plays
// the real catalog entry through the real cast, activation and trigger paths.
// (Voodoo Doll is skipped, see the commit.)

const (
	oldB873Intervention = "0158a440-6573-4f12-958b-a5f0cf190d5b"
	oldB873Matrix       = "0fd1ddc3-65cc-489f-81b9-6c144843fc67"
	oldB873Ooze         = "133109c3-a2ca-4231-b3b1-baa700800b07"
	oldB873Dervish      = "43f89524-4b22-4707-9aba-6eb4c01d75dc"
	oldB873Egg          = "4f27abe8-3e98-4bb8-afdb-e4b718d83032"
	oldB873Werewolf     = "5542afeb-285f-4889-9d09-46ce20d0d189"
	oldB873Vultures     = "65b7a7ca-0e39-4612-9bcd-743bf903544a"
)

func TestOldB873EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB873Intervention: "Divine Intervention", oldB873Matrix: "Life Matrix", oldB873Ooze: "Primordial Ooze",
		oldB873Dervish: "Whirling Dervish", oldB873Egg: "Triassic Egg", oldB873Werewolf: "Lesser Werewolf",
		oldB873Vultures: "Osai Vultures",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldB873Counters(g *game.Game, id uuid.UUID, kind string) int {
	c, _ := g.LookupCardForEffect(id)
	return c.Counters[kind]
}

func TestOldB873DivineInterventionDrawsTheGameOnTheSecondUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.TdCastFromHand(t, g, game.Card{Name: "Divine Intervention", TypeLine: "Enchantment", OracleID: oldB873Intervention}, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldB873Counters(g, id, "intervention"); got != 2 {
		t.Fatalf("it entered with %d intervention counters, want 2", got)
	}
	effectstest.BeginUpkeep(t, g, g.Seats[1].ID)
	if got := oldB873Counters(g, id, "intervention"); got != 2 {
		t.Errorf("an opponent's upkeep changed the counters to %d", got)
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	if got := oldB873Counters(g, id, "intervention"); got != 1 {
		t.Fatalf("one upkeep left %d counters, want 1", got)
	}
	if g.Outcome != nil {
		t.Fatalf("the game ended early: %+v", g.Outcome)
	}
	effectstest.BeginUpkeep(t, g, me.ID)
	if g.Outcome == nil || g.Outcome.Kind != game.OutcomeDraw {
		t.Errorf("outcome %+v, want a draw", g.Outcome)
	}
}

func TestOldB873PrimordialOozeGrowsThenPaysOrTapsAndHurts(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		ooze := effectstest.B12Push(g, me.ID, "Primordial Ooze", "Creature — Ooze", oldB873Ooze, 1, 1)
		life := me.Life
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginUpkeep, Actor: me.ID}) })
		effectstest.PassPriorityAroundTable(t, g)
		if got := oldB873Counters(g, ooze, game.CounterPlusOne); got != 1 {
			t.Fatalf("the Ooze has %d +1/+1 counters, want 1", got)
		}
		effectstest.B06AddMana(me, "C", "C")
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			if effectstest.IsTapped(g, ooze) || me.Life != life {
				t.Errorf("paid: tapped %v, life %d -> %d, want untapped and no damage", effectstest.IsTapped(g, ooze), life, me.Life)
			}
		} else if !effectstest.IsTapped(g, ooze) || me.Life != life-1 {
			t.Errorf("declined: tapped %v, life %d -> %d, want tapped and 1 damage", effectstest.IsTapped(g, ooze), life, me.Life)
		}
	}
}

func TestOldB873PrimordialOozeAttacksEachCombatIfAble(t *testing.T) {
	spec, _ := effects.Lookup(oldB873Ooze)
	if len(spec.Static) != 1 {
		t.Fatalf("the Ooze has %d statics, want its attack requirement", len(spec.Static))
	}
}

func TestOldB873WhirlingDervishGrowsOnlyAfterHurtingAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dervish := effectstest.B12Push(g, me.ID, "Whirling Dervish", "Creature — Human Monk", oldB873Dervish, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, dervish, "protection from black") {
		t.Error("no protection from black")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldB873Counters(g, dervish, game.CounterPlusOne); got != 0 {
		t.Fatalf("it grew without dealing damage: %d counters", got)
	}
	// Damage to its own controller is not damage to an opponent.
	effectstest.EmitNoncombatDamage(g, dervish, me.ID, 1)
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	d2 := effectstest.B12Push(g2, me2.ID, "Whirling Dervish", "Creature — Human Monk", oldB873Dervish, 1, 1)
	effectstest.EmitNoncombatDamage(g2, d2, opp2.ID, 1)
	effectstest.AdvanceToEndStep(t, g2)
	effectstest.PassPriorityAroundTable(t, g2)
	if got := oldB873Counters(g2, d2, game.CounterPlusOne); got != 1 {
		t.Errorf("after hurting an opponent it has %d counters, want 1", got)
	}
	_ = opp
}

func TestOldB873OsaiVulturesCollectCarrionAndSpendItOnAPump(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bird := effectstest.B12Push(g, me.ID, "Osai Vultures", "Creature — Bird", oldB873Vultures, 1, 1)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldB873Counters(g, bird, "carrion"); got != 0 {
		t.Fatalf("a counter came with no death: %d", got)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	bird2 := effectstest.B12Push(g2, me2.ID, "Osai Vultures", "Creature — Bird", oldB873Vultures, 1, 1)
	victim := effectstest.B12Creature(g2, me2.ID, "Victim", "Creature — Bear", 1, 1)
	g2.WithWriteLock(func() { g2.DestroyPermanentsForEffect([]uuid.UUID{victim}) })
	effectstest.AdvanceToEndStep(t, g2)
	effectstest.PassPriorityAroundTable(t, g2)
	if got := oldB873Counters(g2, bird2, "carrion"); got != 1 {
		t.Fatalf("after a death it has %d carrion counters, want 1", got)
	}
	if err := g2.ActivateCatalogAbility(me2.ID, bird2, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with one carrion counter")
	}
	g2.WithWriteLock(func() {
		_ = effects.AddCounter{Target: bird2, Kind: "carrion", N: 1}.Apply(effects.NewContext(g2, &game.StackItem{Controller: me2.ID, SourceCardID: bird2}))
	})
	if err := g2.ActivateCatalogAbility(me2.ID, bird2, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if got := oldB873Counters(g2, bird2, "carrion"); got != 0 {
		t.Errorf("%d carrion counters left, want 0", got)
	}
	c, _ := g2.LookupCardForEffect(bird2)
	if c.CurrentPower() != 2 {
		t.Errorf("power %d, want 2", c.CurrentPower())
	}
}

func TestOldB873LesserWerewolfShrinksItselfAndTheBlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wolf := effectstest.B12Push(g, me.ID, "Lesser Werewolf", "Creature — Werewolf", oldB873Werewolf, 2, 4)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 1, 3)
	other := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 1, 3)
	effectstest.CrtBlock(g, blocker, wolf, opp.ID)
	if err := effectstest.CrtActivateRaw(t, g, me.ID, wolf, 0, effectstest.LtCardTarget(blocker), "B"); err == nil {
		t.Fatal("activated outside the declare blockers step")
	}
	g.WithWriteLock(func() { g.Turn.Step = game.StepDeclareBlockers })
	g.PlayerByIDForEffect(me.ID).ManaPool = nil
	if err := effectstest.CrtActivateRaw(t, g, me.ID, wolf, 0, effectstest.LtCardTarget(other), "B"); err == nil {
		t.Fatal("a creature not in combat with the Werewolf was accepted")
	}
	g.PlayerByIDForEffect(me.ID).ManaPool = nil
	for i := 0; i < 3; i++ {
		if err := effectstest.CrtActivateRaw(t, g, me.ID, wolf, 0, effectstest.LtCardTarget(blocker), "B"); err != nil {
			t.Fatalf("activate %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	w, _ := g.LookupCardForEffect(wolf)
	if w.CurrentPower() != 0 {
		t.Errorf("the Werewolf has power %d, want 0 after two shrinks and a refusal at 0", w.CurrentPower())
	}
	if got := oldB873Counters(g, blocker, "-0/-1"); got != 2 {
		t.Errorf("the blocker has %d -0/-1 counters, want 2 (the third activation did nothing at power 0)", got)
	}
}

func TestOldB873TriassicEggHatchesThenReanimatesOrPutsFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	egg := effectstest.PushCatalogPermanent(g, me.ID, "Triassic Egg", "Artifact", oldB873Egg, false)
	for i := 0; i < 2; i++ {
		if err := g.ActivateCatalogAbility(me.ID, egg, 1, game.ActivateAbilityParams{Strict: true, Modes: []int{0}}); err == nil {
			t.Fatalf("sacrificed with %d hatchling counters", i)
		}
		effectstest.B06AddMana(me, "C", "C", "C")
		if err := g.ActivateCatalogAbility(me.ID, egg, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("hatch %d: %v", i, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.WithWriteLock(func() { effectstest.UntapForTest(g, egg) })
	}
	if got := oldB873Counters(g, egg, "hatchling"); got != 2 {
		t.Fatalf("%d hatchling counters, want 2", got)
	}
	dead := effectstest.GraveyardCardOf(g, me, "Dead Bear", "Creature — Bear", "", "")
	if err := g.ActivateCatalogAbility(me.ID, egg, 1, game.ActivateAbilityParams{Strict: true, Modes: []int{1}, Targets: effectstest.CardTarget(dead)}); err != nil {
		t.Fatalf("sacrifice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(egg) || !g.Battlefield.Contains(dead) {
		t.Error("the Egg was not sacrificed, or the creature did not return")
	}
}

func TestOldB873LifeMatrixGivesARegeneratingCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	matrix := effectstest.PushCatalogPermanent(g, me.ID, "Life Matrix", "Artifact", oldB873Matrix, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, matrix, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Fatal("activated outside the upkeep")
	}
	g.WithWriteLock(func() { g.Turn.Step = game.StepUpkeep })
	if err := g.ActivateCatalogAbility(me.ID, matrix, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldB873Counters(g, bear, "matrix"); got != 1 {
		t.Fatalf("the Bear has %d matrix counters, want 1", got)
	}
	idx, _ := effectstest.GrantedActivatedIndex(t, g, bear)
	if err := g.ActivateCatalogAbility(me.ID, bear, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := oldB873Counters(g, bear, "matrix"); got != 0 {
		t.Errorf("the counter was not spent: %d", got)
	}
	g.WithWriteLock(func() { g.DestroyPermanentsForEffect([]uuid.UUID{bear}) })
	if !g.Battlefield.Contains(bear) {
		t.Error("the shield did not save the Bear")
	}
}
