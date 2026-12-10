package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const trialAndErrorOracle = "2bd30e98-4ce2-4fac-8b3e-6a7f75080025"

func TestTrialAndErrorIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(trialAndErrorOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v completeness=%v caveats=%v", ok, spec.Completeness, spec.Caveats)
	}
}

func castTrialAndError(t *testing.T, g *game.Game, target game.TargetRef) uuid.UUID {
	t.Helper()
	return effectstest.CastCatalogSpell(t, g, "Trial and Error", "Elemental Instant — Fire", trialAndErrorOracle, []game.TargetRef{target})
}

// Countered: the copy is made from the countered spell, aimed anew, and
// deals its 3 damage.
func TestTrialAndErrorCountedIsCopiedWithNewTargets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	id := castTrialAndError(t, g, effectstest.PlayerTarget(me.ID))
	g.WithWriteLock(func() {
		if err := g.CounterTargetForEffect(id); err != nil {
			t.Fatalf("counter: %v", err)
		}
	})
	g.RunStateChecksForTest()
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.AnswerCopyPrompts(t, g, me.ID, opp.ID, 1)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d (the copy's 3 damage)", opp.Life, life-3)
	}
	if !me.Graveyard.Contains(id) {
		t.Error("the countered card is not in the graveyard")
	}
}

// Fizzles: its only target is gone as it resolves (CR 608.2b), so it is
// copied; declining the copy does nothing more.
func TestTrialAndErrorFizzledIsCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	castTrialAndError(t, g, game.TargetRef{Kind: game.TargetCard, ID: bear})
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(bear); err != nil {
			t.Fatalf("remove the target: %v", err)
		}
	})
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.AnswerCopyPrompts(t, g, me.ID, opp.ID, 1)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
}

// A Trial and Error that resolves triggers nothing.
func TestTrialAndErrorResolvingTriggersNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	life := opp.Life
	id := castTrialAndError(t, g, effectstest.PlayerTarget(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-3)
	}
	if !effectstest.StackFullyEmpty(g) || effectstest.LatestTriggerPrompt(g, me.ID) != nil {
		t.Error("a resolved Trial and Error triggered")
	}
	if !me.Graveyard.Contains(id) {
		t.Error("the resolved card is not in the graveyard")
	}
}
