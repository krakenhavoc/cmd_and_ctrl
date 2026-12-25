package game

import (
	"testing"

	"github.com/google/uuid"
)

// replacement_modification_test.go covers #7549: replacement effects on
// different cards that declare the same ReplacementModification apply
// without a CR 616 ordering prompt, and everything short of that still
// asks. The catalog half, with the real cards, is
// cards/effects/tests/r/replacement_modification_test.go.

// declaredDoubler is counterDoubler with its modification declared.
func declaredDoubler(label string) ReplacementEffect {
	r := counterDoubler(label)
	r.Modification = ModifyMultiply(2)
	return r
}

// countersFromTwo places two +1/+1 counters on a bear under two
// permanents with the given effects, and returns the counters it has and
// the ordering prompts asked.
func countersFromTwo(t *testing.T, first, second ReplacementEffect) (counters, prompts int) {
	t.Helper()
	const (
		a = "00000000-0000-4000-8000-000000754901"
		b = "00000000-0000-4000-8000-000000754902"
	)
	stubCatalogReplacements(t, map[string][]ReplacementEffect{a: {first}, b: {second}})
	g := newActiveGame(t)
	owner := g.Seats[0].ID
	pushReplacementSource(g, a, owner)
	pushReplacementSource(g, b, owner)
	bear := pushBear(g, owner)
	if err := g.AddCounter(bear, CounterPlusOne, 2); err != nil {
		t.Fatal(err)
	}
	for _, c := range g.PendingChoices {
		if c.Kind == PendingChoiceReplacementOrder {
			prompts++
		}
	}
	return countersOnCard(g, bear, CounterPlusOne), prompts
}

func TestSameDeclaredModificationAppliesWithoutAPrompt(t *testing.T) {
	if n, asked := countersFromTwo(t, declaredDoubler("A"), declaredDoubler("B")); n != 8 || asked != 0 {
		t.Errorf("%d counters and %d prompts, want 8 (2 × 2 × 2) and none", n, asked)
	}
}

// #7929: multiplying commutes, so a doubler beside a tripler is one answer.
func TestDifferentFactorsApplyWithoutAPrompt(t *testing.T) {
	tripler := declaredDoubler("B")
	tripler.Modification = ModifyMultiply(3)
	tripler.Replace = func(ev *ReplacementEvent, _ *Game, _ *Card) error {
		ev.CounterDelta *= 3
		return nil
	}
	if n, asked := countersFromTwo(t, declaredDoubler("A"), tripler); n != 12 || asked != 0 {
		t.Errorf("%d counters and %d prompts, want 12 (2 × 2 × 3) and none", n, asked)
	}
}

func TestDeclaredModificationStillPrompts(t *testing.T) {
	cases := map[string]func(r *ReplacementEffect){
		"undeclared":         func(r *ReplacementEffect) { r.Modification = ReplacementModification{} },
		"another operation":  func(r *ReplacementEffect) { r.Modification = ModifyAdd(2) },
		"a may":              func(r *ReplacementEffect) { r.Optional = true },
		"a self-replacement": func(r *ReplacementEffect) { r.SelfReplacement = true },
		"reads the amount": func(r *ReplacementEffect) {
			applies := r.AppliesTo
			r.AppliesTo = func(ev *ReplacementEvent, g *Game, src *Card) bool {
				return ev.CounterDelta <= 2 && applies(ev, g, src)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			second := declaredDoubler("B")
			change(&second)
			if n, asked := countersFromTwo(t, declaredDoubler("A"), second); n != 0 || asked != 1 {
				t.Errorf("%d counters and %d prompts, want none placed and 1 prompt", n, asked)
			}
		})
	}
}

// The question whether an effect would still apply is asked of a copy.
func TestModificationProbeLeavesTheEventAlone(t *testing.T) {
	ev := &ReplacementEvent{Kind: RepEventCreateTokens, TokenController: uuid.New(), TokenGroups: []TokenGroup{{Count: 3}}}
	probe := ev.modificationProbe()
	if !ModifyMultiply(2).Apply(probe) || probe.TokenCount() != 6 || ev.TokenCount() != 3 {
		t.Errorf("probe %d and event %d tokens, want 6 and 3", probe.TokenCount(), ev.TokenCount())
	}
}
