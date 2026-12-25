package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// planes_entry_roll_seeded_test.go is #8097: a token's "as this enters,
// roll" was keyed by the token's fresh random ID, because the token is
// given its source ordinal only when its creation is announced, after the
// entry's replacements ran. So two games from the same seed rolled Elvish
// Impersonators' base power and toughness differently, an undo re-rolled
// them, and a seeded Planechase arena game didn't replay.

// impersonatorsRollsFromSeed plays Elvish Impersonation Contest's
// planeswalk-to trigger and the next planar controller's upkeep trigger in
// a game from NewPlaneGame's fixed seed, and returns each token's d6 rolls.
func impersonatorsRollsFromSeed(t *testing.T) [][]int {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, s901Contest)
	effectstest.AdvanceToMain(t, g)
	me := f196Me(g)
	planeswalkToPlane(t, g, s901Contest.Oracle)
	f196Settle(t, g, me.ID, uuid.Nil, false)
	next := effectstest.ToNextUpkeep(t, g)
	f196Settle(t, g, next.ID, uuid.Nil, false)
	var out [][]int
	for _, tok := range s901Impersonators(g) {
		var rolls []int
		for _, ev := range effectstest.RollEventsOf(g) {
			if ev.Source == tok.InstanceID && ev.Sides == 6 {
				rolls = append(rolls, ev.Amount)
			}
		}
		out = append(out, rolls)
	}
	if len(out) != 2 {
		t.Fatalf("%d Elvish Impersonators, want 2", len(out))
	}
	return out
}

func TestATokensEntryRollIsSeeded(t *testing.T) {
	first := impersonatorsRollsFromSeed(t)
	for range 4 {
		again := impersonatorsRollsFromSeed(t)
		for i := range first {
			if len(first[i]) != 2 || len(again[i]) != 2 || first[i][0] != again[i][0] || first[i][1] != again[i][1] {
				t.Fatalf("token %d rolled %v in one game and %v in another from the same seed", i, first[i], again[i])
			}
		}
	}
}
