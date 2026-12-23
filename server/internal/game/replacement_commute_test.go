package game

import (
	"testing"

	"github.com/google/uuid"
)

// replacement_commute_test.go — #7549: two DIFFERENT cards that declare
// the same modification are not a CR 616 ordering question. The
// catalog-facing half (real cards, and every declaration probed against
// its Replace) is in cards/effects/tests/ex.

// counterStep is a counter replacement that adds or multiplies, declaring
// the family it belongs to.
func counterStep(label string, commutes ReplacementCommute, step func(int) int) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventCounterPlaced},
		AppliesTo: func(ev *ReplacementEvent, g *Game, src *Card) bool {
			if ev.Kind != RepEventCounter || src == nil || ev.CounterDelta <= 0 {
				return false
			}
			target, ok := g.LookupCardForEffect(ev.CounterTarget)
			return ok && target.Controller == src.Controller
		},
		Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
			ev.CounterDelta = step(ev.CounterDelta)
			return nil
		},
		Controller: func(_ *ReplacementEvent, _ *Game, src *Card) uuid.UUID { return src.Controller },
		Commutes:   commutes,
		Label:      label,
	}
}

func plusOne(n int) int { return n + 1 }
func double(n int) int  { return n * 2 }

const (
	commuteOracleA = "00000000-0000-4000-8000-0000000e7527"
	commuteOracleB = "00000000-0000-4000-8000-0000000e7528"
)

func commuteGame(t *testing.T, a, b ReplacementEffect) (*Game, uuid.UUID) {
	t.Helper()
	stubCatalogReplacements(t, map[string][]ReplacementEffect{
		commuteOracleA: {a},
		commuteOracleB: {b},
	})
	g := newActiveGame(t)
	owner := g.Seats[0].ID
	pushReplacementSource(g, commuteOracleA, owner)
	pushReplacementSource(g, commuteOracleB, owner)
	return g, pushBear(g, owner)
}

// Hardened Scales and Benevolent Hydra: two cards, one "+1" each. Either
// order puts three counters, so nobody is asked.
func TestTwoDifferentCardsOneDeclaredModificationApplyWithoutAPrompt(t *testing.T) {
	g, bear := commuteGame(t,
		counterStep("Scales", CommuteCounterAdd, plusOne),
		counterStep("Hydra", CommuteCounterAdd, plusOne))
	if err := g.AddCounter(bear, "+1/+1", 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("pending choices = %d, want 0 (two adders give 3 in either order)", len(g.PendingChoices))
	}
	if got := countersOnCard(g, bear, "+1/+1"); got != 3 {
		t.Errorf("counters = %d, want 3 (1 + 1 + 1, both applied)", got)
	}
}

// Two doublers from different cards: four counters either way.
func TestTwoDifferentMultipliersApplyWithoutAPrompt(t *testing.T) {
	g, bear := commuteGame(t,
		counterStep("Season", CommuteCounterMultiply, double),
		counterStep("Branching", CommuteCounterMultiply, double))
	if err := g.AddCounter(bear, "+1/+1", 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("pending choices = %d, want 0", len(g.PendingChoices))
	}
	if got := countersOnCard(g, bear, "+1/+1"); got != 4 {
		t.Errorf("counters = %d, want 4", got)
	}
}

// Scales and Season: 1+1 then ×2 is 4, ×2 then +1 is 3. The families
// differ, so CR 616.1 asks.
func TestAnAdderAndAMultiplierStillPrompt(t *testing.T) {
	g, bear := commuteGame(t,
		counterStep("Scales", CommuteCounterAdd, plusOne),
		counterStep("Season", CommuteCounterMultiply, double))
	if err := g.AddCounter(bear, "+1/+1", 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != PendingChoiceReplacementOrder {
		t.Fatalf("pending choices = %+v, want one CR 616 ordering prompt", g.PendingChoices)
	}
}

// One effect that declares nothing keeps the prompt: the engine cannot
// read its closure.
func TestAnUndeclaredEffectBesideADeclaredOneStillPrompts(t *testing.T) {
	g, bear := commuteGame(t,
		counterStep("Scales", CommuteCounterAdd, plusOne),
		counterStep("Mystery", CommuteNone, plusOne))
	if err := g.AddCounter(bear, "+1/+1", 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if len(g.PendingChoices) != 1 {
		t.Fatalf("pending choices = %d, want 1", len(g.PendingChoices))
	}
}

// A "may" is never applied unasked, whatever it declares.
func TestADeclaredEffectThatAsksItsOwnQuestionStillPrompts(t *testing.T) {
	may := counterStep("Maybe", CommuteCounterAdd, plusOne)
	may.Optional = true
	if allCommute([]activeReplacement{{effect: counterStep("Scales", CommuteCounterAdd, plusOne)}, {effect: may}}) {
		t.Fatal("allCommute folded an Optional effect into a family")
	}
	self := counterStep("Self", CommuteCounterAdd, plusOne)
	self.SelfReplacement = true
	if allCommute([]activeReplacement{{effect: counterStep("Scales", CommuteCounterAdd, plusOne)}, {effect: self}}) {
		t.Fatal("allCommute folded a self-replacement effect into a family")
	}
	if allCommute([]activeReplacement{{effect: counterStep("Scales", CommuteCounterAdd, plusOne)}}) {
		t.Fatal("allCommute is true for one effect, which is never an ordering question")
	}
}
