package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_17_cards_test.go — GAP8 batch g032 (seam S8-17, #6479): last
// strike and triple strike on catalog cards, played through real combat.

const (
	s817Zombie  = "058aaeab-289e-43a8-9718-e38089a235d5"
	s817Goblin  = "0c7d18bc-7527-472e-bf0f-6b06ff1c541a"
	s817Garbage = "f6900374-1862-4195-9e12-c2592f4b9b8f"
)

func TestS817CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s817Zombie: "Extremely Slow Zombie", s817Goblin: "Three-Headed Goblin", s817Garbage: "Garbage Elemental",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v (registered %v)", name, spec, ok)
		}
	}
}

// s817LifeAt runs the combat on to `step` and reports how much life the
// defender has lost.
func s817LifeAt(t *testing.T, g *game.Game, def *game.Player, start int, step game.Step) int {
	t.Helper()
	effectstest.AdvanceTo(t, g, step)
	return start - def.Life
}

func TestS817ExtremelySlowZombieDealsItsDamageAfterRegularDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.BnsActive(g)
	effectstest.AdvanceToMain(t, g)
	zombie := effectstest.B12Push(g, me.ID, "Extremely Slow Zombie", "Creature — Zombie", s817Zombie, 3, 3)
	if !effectstest.HasEffectiveKeyword(t, g, zombie, "last strike") {
		t.Fatal("no last strike")
	}
	blocker := effectstest.B12Creature(g, opp.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, zombie)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, zombie); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	if effectstest.FindBattlefieldCardForTest(g, blocker) == nil {
		t.Fatal("the blocker died in the regular step; the Zombie's damage comes after")
	}
	if c := effectstest.FindBattlefieldCardForTest(g, zombie); c == nil || c.DamageMarked != 2 {
		t.Fatalf("the Zombie should have taken the Bears' 2 regular damage: %+v", c)
	}
	effectstest.AdvanceTo(t, g, game.StepLastStrikeDamage)
	if effectstest.FindBattlefieldCardForTest(g, blocker) != nil {
		t.Error("the Bears survived the Zombie's last-strike damage")
	}
}

func TestS817ThreeHeadedGoblinHitsThreeTimes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.BnsActive(g)
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.B12Push(g, me.ID, "Three-Headed Goblin", "Creature — Goblin Mutant", s817Goblin, 3, 3)
	start := opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, goblin)
	if got := s817LifeAt(t, g, opp, start, game.StepFirstStrikeDamage); got != 3 {
		t.Fatalf("after the first-strike step: lost %d, want 3", got)
	}
	if got := s817LifeAt(t, g, opp, start, game.StepCombatDamage); got != 6 {
		t.Fatalf("after the regular step: lost %d, want 6", got)
	}
	if got := s817LifeAt(t, g, opp, start, game.StepLastStrikeDamage); got != 9 {
		t.Fatalf("after the last-strike step: lost %d, want 9", got)
	}
	if got := s817LifeAt(t, g, opp, start, game.StepEndCombat); got != 9 {
		t.Errorf("after combat: lost %d, want 9", got)
	}
}

func TestS817GarbageElementalLastStrikeAndBattalion(t *testing.T) {
	for _, others := range []int{1, 2} {
		g := effectstest.NewCatalogGame(t)
		me, opp := effectstest.BnsActive(g)
		effectstest.AdvanceToMain(t, g)
		ge := effectstest.B12Push(g, me.ID, "Garbage Elemental", "Creature — Elemental", s817Garbage, 6, 5)
		if !effectstest.HasEffectiveKeyword(t, g, ge, "last strike") {
			t.Fatal("no last strike")
		}
		attackers := []uuid.UUID{ge}
		for i := 0; i < others; i++ {
			attackers = append(attackers, effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2))
		}
		blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
		effectstest.DeclareAttack(t, g, opp.ID, attackers...)
		if others == 2 {
			effectstest.AnswerTriggerTargets(t, g, me.ID, blocker)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		err := g.DeclareBlocker(blocker, ge)
		if others == 2 {
			if err == nil {
				t.Error("battalion: the targeted creature blocked")
			}
			continue
		}
		if err != nil {
			t.Fatalf("no battalion: blocker refused: %v", err)
		}
		effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		if c := effectstest.FindBattlefieldCardForTest(g, ge); c == nil || c.DamageMarked != 2 {
			t.Fatalf("the Elemental should have taken 2 regular damage first: %+v", c)
		}
		if effectstest.FindBattlefieldCardForTest(g, blocker) == nil {
			t.Fatal("the blocker died before the last-strike step")
		}
		effectstest.AdvanceTo(t, g, game.StepLastStrikeDamage)
		if effectstest.FindBattlefieldCardForTest(g, blocker) != nil {
			t.Error("the blocker survived the last-strike damage")
		}
	}
}
