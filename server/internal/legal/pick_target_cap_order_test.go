package legal_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// pick_target_cap_order_test.go — #8113: a trigger's "any number of
// target permanents" walks its candidates into sets up to the cap. They
// came in battlefield order, so Strixhaven Rivalry's chaos offered eleven
// lands and never the creature with counters (seed 8087102, round 7). Past
// the cap they are now ranked through Options.OrderTargets, as a cast's
// targets are.

const oracleDeepglowSkate = "debce64a-18bd-42f5-9e85-158c2242e9e9"

// skatePrompt casts Deepglow Skate ("double the counters on any number of
// target permanents") for the active seat over n lands and one big
// creature put onto the battlefield last, and passes until the trigger
// asks for its targets.
func skatePrompt(t *testing.T, n int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	clearHand(active)
	skate := handCard(active, game.Card{
		Name: "Deepglow Skate", TypeLine: "Creature — Fish",
		OracleID: oracleDeepglowSkate, ManaCost: "{4}{U}", Power: 3, Toughness: 3,
	})
	lands(g, active, "Island", "Island", n)
	big := battlefieldCard(g, active, creature("Countered Giant", "{4}{G}", 9, 9))
	advanceTo(t, g, game.StepPrecombatMain)
	if err := g.CastSpell(active.ID, skate, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast Deepglow Skate: %v", err)
	}
	for i := 0; i < 8 && len(g.PendingChoices) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.PendingChoices) == 0 || g.PendingChoices[0].Kind != game.PendingChoicePickTarget {
		t.Fatal("expected Deepglow Skate's pick_target prompt")
	}
	return g, active, big
}

func offersTarget(t *testing.T, moves []legal.Move, id uuid.UUID) bool {
	t.Helper()
	for _, m := range moves {
		if slices.Contains(answerTargets(t, m), id) {
			return true
		}
	}
	return false
}

// Fifteen lands and the giant: the engine's order cuts the giant, and the
// ranked order offers it.
func TestPickTargetSetsPastTheCapAreRanked(t *testing.T) {
	g, active, big := skatePrompt(t, 15)
	if offersTarget(t, legal.EnumerateFor(g, active.ID), big) {
		t.Fatal("the giant reached the cap without ranking; the test no longer shows the cut")
	}
	power := map[uuid.UUID]float64{big: 9}
	moves := legal.EnumerateForWithOptions(g, active.ID, legal.Options{
		OrderTargets: func(c legal.TargetCandidate) float64 { return power[c.ID] },
	})
	if !offersTarget(t, moves, big) {
		t.Errorf("the giant was not offered past the cap: %v", labels(moves))
	}
	dispatchAll(t, g, active.ID, moves)
}
