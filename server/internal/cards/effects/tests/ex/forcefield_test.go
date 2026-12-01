package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// forcefield_test.go — Forcefield (Limited Edition Alpha, S82 second pass,
// #5642).

const forcefieldOracle = "bd6823fb-a696-4e6d-9c5e-3b55dfe03730"

func TestForcefieldIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(forcefieldOracle)
	if !ok {
		t.Fatal("Forcefield is not registered")
	}
	if spec.Name != "Forcefield" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// forcefieldCombat has the active player attack the defender, who controls
// Forcefield, with `attackers`, blocks `blocked` with a wall, and gives the
// defender priority in the declare blockers step.
func forcefieldCombat(t *testing.T, g *game.Game, blocked uuid.UUID, attackers ...uuid.UUID) {
	t.Helper()
	def := g.Seats[1]
	var wall uuid.UUID
	if blocked != uuid.Nil {
		wall = effectstest.B12Creature(g, def.ID, "Wall", "Creature — Wall", 0, 8)
	}
	effectstest.DeclareAttack(t, g, def.ID, attackers...)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if blocked != uuid.Nil {
		if err := g.DeclareBlocker(wall, blocked); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	for g.Turn.PriorityHolder != 1 {
		effectstest.PassPriorityOnce(t, g)
		if g.Turn.Step != game.StepDeclareBlockers {
			t.Fatalf("left the declare blockers step before the defender had priority")
		}
	}
}

// The clause it was skipped for: the chosen unblocked creature's combat
// damage to you is reduced to 1. Another unblocked attacker's is not
// touched, and a blocked attacker is never offered.
func TestForcefieldPreventsAllButOneOfTheChosenCreaturesCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, def := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ff := effectstest.PushCatalogPermanent(g, def.ID, "Forcefield", "Artifact", forcefieldOracle, false)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Giant", 6, 6)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	walled := effectstest.B12Creature(g, me.ID, "Walled", "Creature — Ox", 3, 3)
	forcefieldCombat(t, g, walled, big, small, walled)

	effectstest.B06AddMana(def, "C")
	effectstest.Pr7Activate(t, g, def.ID, ff, 0, game.ActivateAbilityParams{Strict: true})
	prompt := effectstest.Pr7SourcePrompt(t, g)
	if !effectstest.Pr7Offers(prompt, big) || !effectstest.Pr7Offers(prompt, small) || effectstest.Pr7Offers(prompt, walled) {
		t.Fatalf("offered %v, want the two unblocked attackers only", prompt.ChooseCards)
	}
	effectstest.Pr7Choose(t, g, def.ID, big)

	life := def.Life
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - def.Life; got != 3 {
		t.Errorf("lost %d, want 3: 1 from the chosen 6/6 and 2 from the other attacker", got)
	}
}

// With no unblocked creature (before blockers), nothing is offered and no
// shield is made.
func TestForcefieldWithNoUnblockedCreatureDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, def := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	ff := effectstest.PushCatalogPermanent(g, me.ID, "Forcefield", "Artifact", forcefieldOracle, false)
	effectstest.B12Creature(g, def.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "C")
	effectstest.Pr7Activate(t, g, me.ID, ff, 0, game.ActivateAbilityParams{Strict: true})
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseSource {
			t.Fatalf("a source prompt went up with no unblocked creature: %v", c.ChooseCards)
		}
	}
	if n := len(g.ScopedEffects); n != 0 {
		t.Errorf("%d records, want no shield", n)
	}
}

// The ability needs its {1}.
func TestForcefieldRefusesAnEmptyPool(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ff := effectstest.PushCatalogPermanent(g, me.ID, "Forcefield", "Artifact", forcefieldOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, ff, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with an empty pool")
	}
}
